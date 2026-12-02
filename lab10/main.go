package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("super_secret_key_12345")

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== ЛАБОРАТОРНАЯ 10: БЕЗОПАСНОСТЬ ===")
		fmt.Println("1. Хэширование (MD5, SHA-256, SHA-512)")
		fmt.Println("2. Проверка целостности (сравнить с хэшем)")
		fmt.Println("3. AES Шифрование")
		fmt.Println("4. AES Расшифровка")
		fmt.Println("5. JWT Токены (Защита API)")
		fmt.Println("6. RSA Подпись и Проверка (Асимметричное шифрование)")
		fmt.Println("7. Запустить HTTPS/TLS сервер (Защищенный канал)")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			hashText(reader)
		case "2":
			checkIntegrity(reader)
		case "3":
			encryptText(reader)
		case "4":
			decryptText(reader)
		case "5":
			generateToken(reader)
		case "6":
			rsaSignAndVerify(reader)
		case "7":
			runTLSServer()
		case "0":
			return
		default:
			fmt.Println("Неверный выбор.")
		}
	}
}

// ==========================================
// ПУНКТ 1: ХЭШИРОВАНИЕ
// ==========================================
func hashText(reader *bufio.Reader) {
	fmt.Print("Введите строку: ")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)

	md5Hash := md5.Sum([]byte(text))
	fmt.Printf("MD5:     %x\n", md5Hash)
	sha256Hash := sha256.Sum256([]byte(text))
	fmt.Printf("SHA-256: %x\n", sha256Hash)
	sha512Hash := sha512.Sum512([]byte(text))
	fmt.Printf("SHA-512: %x\n", sha512Hash)
}

func checkIntegrity(reader *bufio.Reader) {
	fmt.Print("Введите строку: ")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)

	fmt.Print("Введите хэш SHA-256: ")
	inputHash, _ := reader.ReadString('\n')
	inputHash = strings.TrimSpace(inputHash)

	actualHash := sha256.Sum256([]byte(text))
	if fmt.Sprintf("%x", actualHash) == inputHash {
		fmt.Println("✅ Хэши совпадают! Данные целы.")
	} else {
		fmt.Println("❌ Хэши НЕ совпадают!")
	}
}

// ==========================================
// ПУНКТ 2: AES ШИФРОВАНИЕ
// ==========================================
func encryptText(reader *bufio.Reader) {
	fmt.Print("Введите текст: ")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)

	fmt.Print("Введите ключ (16 символов): ")
	keyStr, _ := reader.ReadString('\n')
	keyStr = strings.TrimSpace(keyStr)

	key := make([]byte, 16)
	copy(key, []byte(keyStr))

	encrypted, err := encryptAES([]byte(text), key)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Printf("Зашифровано (hex): %x\n", encrypted)
}

func decryptText(reader *bufio.Reader) {
	fmt.Print("Введите зашифрованный текст (hex): ")
	encHex, _ := reader.ReadString('\n')
	encBytes, _ := hex.DecodeString(strings.TrimSpace(encHex))

	fmt.Print("Введите ключ: ")
	keyStr, _ := reader.ReadString('\n')
	key := make([]byte, 16)
	copy(key, []byte(strings.TrimSpace(keyStr)))

	decrypted, err := decryptAES(encBytes, key)
	if err != nil {
		fmt.Println("❌ Неверный ключ!")
		return
	}
	fmt.Println("✅ Расшифровано:", string(decrypted))
}

func encryptAES(text, key []byte) ([]byte, error) {
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)
	return gcm.Seal(nonce, nonce, text, nil), nil
}

func decryptAES(ciphertext, key []byte) ([]byte, error) {
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce, ciphertext := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// ==========================================
// ПУНКТ 5: JWT
// ==========================================
func generateToken(reader *bufio.Reader) {
	fmt.Print("Введите логин: ")
	username, _ := reader.ReadString('\n')
	claims := &jwt.RegisteredClaims{Subject: strings.TrimSpace(username), ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute))}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(jwtKey)
	fmt.Println("\nВаш JWT токен:", tokenString)
}

// ==========================================
// ПУНКТ 3: RSA ПОДПИСЬ
// ==========================================
func rsaSignAndVerify(reader *bufio.Reader) {
	fmt.Println("Генерация ключей RSA (2048 бит)...")
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	publicKey := &privateKey.PublicKey

	// Сохраняем ключи в файлы
	saveKeyToFile("private.pem", privateKey)
	saveKeyToFile("public.pem", publicKey)
	fmt.Println("Ключи сохранены в private.pem и public.pem")

	fmt.Print("Введите сообщение для подписи: ")
	message, _ := reader.ReadString('\n')
	message = strings.TrimSpace(message)

	// Подпись
	hashed := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, 5, hashed[:]) // 5 = crypto.SHA256
	if err != nil {
		fmt.Println("Ошибка подписи:", err)
		return
	}
	fmt.Printf("Подпись (hex): %x\n", signature)

	// Проверка
	err = rsa.VerifyPKCS1v15(publicKey, 5, hashed[:], signature)
	if err == nil {
		fmt.Println("✅ Подпись верна! Сообщение подлинное.")
	} else {
		fmt.Println("❌ Подпись неверна! Сообщение изменено.")
	}
}

func saveKeyToFile(filename string, key interface{}) {
	var block *pem.Block
	if priv, ok := key.(*rsa.PrivateKey); ok {
		block = &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)}
	} else if pub, ok := key.(*rsa.PublicKey); ok {
		bytes, _ := x509.MarshalPKIXPublicKey(pub)
		block = &pem.Block{Type: "PUBLIC KEY", Bytes: bytes}
	}
	file, _ := os.Create(filename)
	pem.Encode(file, block)
	file.Close()
}

// ==========================================
// ПУНКТ 4: TLS СЕРВЕР
// ==========================================
func runTLSServer() {
	fmt.Println("ВНИМАНИЕ: Для работы TLS нужны файлы cert.pem и key.pem.")
	fmt.Println("Если их нет, создайте их через OpenSSL.")
	fmt.Println("Сервер запущен на https://localhost:8443")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Привет! Это защищенный HTTPS канал (TLS).")
	})

	err := http.ListenAndServeTLS(":8443", "cert.pem", "key.pem", nil)
	if err != nil {
		fmt.Println("\nОшибка запуска TLS:", err)
		fmt.Println("Убедитесь, что у вас есть сертификат (cert.pem) и ключ (key.pem).")
	}
}
