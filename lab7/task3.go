package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Сервер
type Server struct {
	listener net.Listener
	wg       sync.WaitGroup    // ждём активные соединения
	conns    map[net.Conn]bool // активные соединения
	mu       sync.Mutex        // защита map
}

// Создаём сервер
func NewServer() (*Server, error) {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		return nil, err
	}
	return &Server{
		listener: listener,
		conns:    make(map[net.Conn]bool),
	}, nil
}

// Запуск сервера
func (s *Server) Start(ctx context.Context) {
	fmt.Println("Сервер запущен на порту 8080")

	// Горутина для приёма соединений
	go func() {
		for {
			conn, err := s.listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return // сервер останавливается
				default:
					fmt.Println("Ошибка приёма:", err)
					continue
				}
			}

			// Регистрируем соединение
			s.mu.Lock()
			s.conns[conn] = true
			s.mu.Unlock()

			// Обслуживаем клиента в отдельной горутине
			s.wg.Add(1)
			go s.handleClient(ctx, conn)
		}
	}()

	// Ждём сигнала остановки
	<-ctx.Done()
	fmt.Println("\nПолучен сигнал остановки...")
	s.shutdown()
}

// Обработка одного клиента
func (s *Server) handleClient(ctx context.Context, conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()
	defer func() {
		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
	}()

	reader := bufio.NewReader(conn)

	for {
		// Проверяем, не остановлен ли сервер
		select {
		case <-ctx.Done():
			conn.Write([]byte("Сервер завершает работу\n"))
			return
		default:
		}

		// Читаем сообщение
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Клиент отключился")
			return
		}

		fmt.Printf("Получено от %s: %s", conn.RemoteAddr(), message)

		// Отправляем подтверждение
		reply := "Сообщение получено: " + message
		conn.Write([]byte(reply))
	}
}

// Graceful shutdown
func (s *Server) shutdown() {
	fmt.Println("Останавливаем сервер...")

	// 1. Прекращаем принимать новые соединения
	s.listener.Close()

	// 2. Отправляем сигнал всем активным соединениям
	s.mu.Lock()
	for conn := range s.conns {
		conn.Write([]byte("Сервер завершает работу\n"))
		conn.Close()
	}
	s.mu.Unlock()

	// 3. Ждём завершения всех горутин (с таймаутом)
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("Все соединения корректно завершены")
	case <-time.After(5 * time.Second):
		fmt.Println("Таймаут: некоторые соединения не завершились")
	}
}

func main() {
	// Создаём сервер
	server, err := NewServer()
	if err != nil {
		fmt.Println("Ошибка запуска:", err)
		return
	}

	// Контекст для отмены
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Ловим Ctrl+C
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel() // сигнал остановки
	}()

	// Запускаем сервер (блокируется до остановки)
	server.Start(ctx)
	fmt.Println("Сервер остановлен")
}
