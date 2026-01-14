# TLS в Go

## Основы TLS

```
┌─────────────────────────────────────────────────────────────────┐
│                      TLS Handshake                               │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  Client                                        Server            │
│    │                                              │              │
│    │──── ClientHello (supported ciphers) ────────▶│              │
│    │                                              │              │
│    │◀─── ServerHello + Certificate ──────────────│              │
│    │                                              │              │
│    │──── Key Exchange ───────────────────────────▶│              │
│    │                                              │              │
│    │◀─── Finished ───────────────────────────────│              │
│    │                                              │              │
│    │◀════ Encrypted Communication ══════════════▶│              │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## HTTPS Server

### Базовая настройка

```go
func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/", handler)

    server := &http.Server{
        Addr:    ":443",
        Handler: mux,
        TLSConfig: &tls.Config{
            MinVersion: tls.VersionTLS12,
            CurvePreferences: []tls.CurveID{
                tls.X25519,
                tls.CurveP256,
            },
            CipherSuites: []uint16{
                tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
                tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
                tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
                tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
            },
        },
    }

    log.Fatal(server.ListenAndServeTLS("cert.pem", "key.pem"))
}
```

### Современная конфигурация (TLS 1.3)

```go
func secureTLSConfig() *tls.Config {
    return &tls.Config{
        MinVersion: tls.VersionTLS13, // Только TLS 1.3
        // CipherSuites не нужны для TLS 1.3 - выбираются автоматически
    }
}
```

### Let's Encrypt с autocert

```go
import "golang.org/x/crypto/acme/autocert"

func main() {
    certManager := autocert.Manager{
        Prompt:     autocert.AcceptTOS,
        HostPolicy: autocert.HostWhitelist("example.com", "www.example.com"),
        Cache:      autocert.DirCache("/var/www/.cache"),
    }

    server := &http.Server{
        Addr:    ":443",
        Handler: mux,
        TLSConfig: &tls.Config{
            GetCertificate: certManager.GetCertificate,
            MinVersion:     tls.VersionTLS12,
        },
    }

    // HTTP сервер для ACME challenge
    go http.ListenAndServe(":80", certManager.HTTPHandler(nil))

    log.Fatal(server.ListenAndServeTLS("", ""))
}
```

---

## HTTPS Client

### Базовый клиент

```go
func main() {
    client := &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: &tls.Config{
                MinVersion: tls.VersionTLS12,
            },
        },
        Timeout: 30 * time.Second,
    }

    resp, err := client.Get("https://example.com")
    // ...
}
```

### Кастомный CA (для internal сервисов)

```go
func clientWithCustomCA(caFile string) (*http.Client, error) {
    caCert, err := os.ReadFile(caFile)
    if err != nil {
        return nil, err
    }

    caCertPool := x509.NewCertPool()
    if !caCertPool.AppendCertsFromPEM(caCert) {
        return nil, errors.New("failed to add CA cert")
    }

    return &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: &tls.Config{
                RootCAs:    caCertPool,
                MinVersion: tls.VersionTLS12,
            },
        },
    }, nil
}
```

### Skip verify (ТОЛЬКО для тестов!)

```go
// НИКОГДА не используйте в production!
client := &http.Client{
    Transport: &http.Transport{
        TLSClientConfig: &tls.Config{
            InsecureSkipVerify: true, // ОПАСНО!
        },
    },
}
```

---

## mTLS (Mutual TLS)

Двусторонняя аутентификация - и сервер, и клиент предъявляют сертификаты.

```
┌─────────────────────────────────────────────────────────────────┐
│                         mTLS                                     │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  Client                                        Server            │
│    │                                              │              │
│    │──── ClientHello ────────────────────────────▶│              │
│    │                                              │              │
│    │◀─── ServerHello + Server Certificate ───────│              │
│    │◀─── CertificateRequest ─────────────────────│              │
│    │                                              │              │
│    │──── Client Certificate ─────────────────────▶│              │
│    │──── CertificateVerify ──────────────────────▶│              │
│    │                                              │              │
│    │◀════ Encrypted Communication ══════════════▶│              │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### mTLS Server

```go
func mTLSServer(certFile, keyFile, caFile string) error {
    // Загружаем CA для проверки клиентских сертификатов
    caCert, err := os.ReadFile(caFile)
    if err != nil {
        return err
    }
    caCertPool := x509.NewCertPool()
    caCertPool.AppendCertsFromPEM(caCert)

    tlsConfig := &tls.Config{
        ClientCAs:  caCertPool,
        ClientAuth: tls.RequireAndVerifyClientCert, // Требуем сертификат
        MinVersion: tls.VersionTLS12,
    }

    server := &http.Server{
        Addr:      ":443",
        Handler:   mux,
        TLSConfig: tlsConfig,
    }

    return server.ListenAndServeTLS(certFile, keyFile)
}

// Получение информации о клиенте из сертификата
func handler(w http.ResponseWriter, r *http.Request) {
    if r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
        clientCert := r.TLS.PeerCertificates[0]
        
        log.Printf("Client: %s", clientCert.Subject.CommonName)
        log.Printf("Issuer: %s", clientCert.Issuer.CommonName)
        log.Printf("Serial: %s", clientCert.SerialNumber)
        
        // Можно использовать CN для авторизации
        if clientCert.Subject.CommonName == "trusted-service" {
            // Разрешаем доступ
        }
    }
}
```

### mTLS Client

```go
func mTLSClient(certFile, keyFile, caFile string) (*http.Client, error) {
    // Загружаем клиентский сертификат
    cert, err := tls.LoadX509KeyPair(certFile, keyFile)
    if err != nil {
        return nil, err
    }

    // Загружаем CA для проверки сервера
    caCert, err := os.ReadFile(caFile)
    if err != nil {
        return nil, err
    }
    caCertPool := x509.NewCertPool()
    caCertPool.AppendCertsFromPEM(caCert)

    return &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: &tls.Config{
                Certificates: []tls.Certificate{cert},
                RootCAs:      caCertPool,
                MinVersion:   tls.VersionTLS12,
            },
        },
    }, nil
}
```

---

## Генерация сертификатов

### Self-signed для разработки

```bash
# Генерация CA
openssl genrsa -out ca.key 4096
openssl req -new -x509 -days 365 -key ca.key -out ca.crt \
    -subj "/CN=My CA"

# Генерация серверного сертификата
openssl genrsa -out server.key 2048
openssl req -new -key server.key -out server.csr \
    -subj "/CN=localhost"
openssl x509 -req -days 365 -in server.csr -CA ca.crt -CAkey ca.key \
    -CAcreateserial -out server.crt \
    -extfile <(echo "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Генерация клиентского сертификата (для mTLS)
openssl genrsa -out client.key 2048
openssl req -new -key client.key -out client.csr \
    -subj "/CN=my-client"
openssl x509 -req -days 365 -in client.csr -CA ca.crt -CAkey ca.key \
    -CAcreateserial -out client.crt
```

### Программная генерация

```go
func generateSelfSignedCert() ([]byte, []byte, error) {
    priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
    if err != nil {
        return nil, nil, err
    }

    template := x509.Certificate{
        SerialNumber: big.NewInt(1),
        Subject: pkix.Name{
            Organization: []string{"My Org"},
            CommonName:   "localhost",
        },
        NotBefore:             time.Now(),
        NotAfter:              time.Now().Add(365 * 24 * time.Hour),
        KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
        ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
        BasicConstraintsValid: true,
        DNSNames:              []string{"localhost"},
        IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
    }

    certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
    if err != nil {
        return nil, nil, err
    }

    certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
    
    privDER, err := x509.MarshalECPrivateKey(priv)
    if err != nil {
        return nil, nil, err
    }
    keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: privDER})

    return certPEM, keyPEM, nil
}
```

---

## Certificate Pinning

Защита от MITM даже при компрометации CA.

```go
func pinnedClient(expectedFingerprint string) *http.Client {
    return &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: &tls.Config{
                VerifyPeerCertificate: func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
                    for _, rawCert := range rawCerts {
                        fingerprint := sha256.Sum256(rawCert)
                        if hex.EncodeToString(fingerprint[:]) == expectedFingerprint {
                            return nil
                        }
                    }
                    return errors.New("certificate fingerprint mismatch")
                },
            },
        },
    }
}

// Получение fingerprint сертификата
func getCertFingerprint(certFile string) (string, error) {
    certPEM, err := os.ReadFile(certFile)
    if err != nil {
        return "", err
    }
    
    block, _ := pem.Decode(certPEM)
    fingerprint := sha256.Sum256(block.Bytes)
    return hex.EncodeToString(fingerprint[:]), nil
}
```

---

## gRPC с TLS

### Server

```go
import "google.golang.org/grpc/credentials"

func grpcServerWithTLS(certFile, keyFile string) (*grpc.Server, error) {
    creds, err := credentials.NewServerTLSFromFile(certFile, keyFile)
    if err != nil {
        return nil, err
    }

    server := grpc.NewServer(grpc.Creds(creds))
    return server, nil
}
```

### Client

```go
func grpcClientWithTLS(serverAddr, caFile string) (*grpc.ClientConn, error) {
    creds, err := credentials.NewClientTLSFromFile(caFile, "")
    if err != nil {
        return nil, err
    }

    return grpc.Dial(serverAddr, grpc.WithTransportCredentials(creds))
}
```

### gRPC с mTLS

```go
func grpcServerWithMTLS(certFile, keyFile, caFile string) (*grpc.Server, error) {
    cert, err := tls.LoadX509KeyPair(certFile, keyFile)
    if err != nil {
        return nil, err
    }

    caCert, err := os.ReadFile(caFile)
    if err != nil {
        return nil, err
    }
    caCertPool := x509.NewCertPool()
    caCertPool.AppendCertsFromPEM(caCert)

    tlsConfig := &tls.Config{
        Certificates: []tls.Certificate{cert},
        ClientCAs:    caCertPool,
        ClientAuth:   tls.RequireAndVerifyClientCert,
    }

    creds := credentials.NewTLS(tlsConfig)
    return grpc.NewServer(grpc.Creds(creds)), nil
}
```

---

## TLS в Kubernetes

### Cert-manager

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: my-service-cert
spec:
  secretName: my-service-tls
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - my-service.example.com
```

### Использование в Pod

```yaml
apiVersion: v1
kind: Pod
spec:
  containers:
    - name: app
      volumeMounts:
        - name: tls
          mountPath: /etc/tls
          readOnly: true
  volumes:
    - name: tls
      secret:
        secretName: my-service-tls
```

```go
// В приложении
server.ListenAndServeTLS("/etc/tls/tls.crt", "/etc/tls/tls.key")
```

---

## Ротация сертификатов

```go
type CertReloader struct {
    certFile string
    keyFile  string
    cert     *tls.Certificate
    mu       sync.RWMutex
}

func NewCertReloader(certFile, keyFile string) (*CertReloader, error) {
    r := &CertReloader{
        certFile: certFile,
        keyFile:  keyFile,
    }
    if err := r.reload(); err != nil {
        return nil, err
    }
    return r, nil
}

func (r *CertReloader) reload() error {
    cert, err := tls.LoadX509KeyPair(r.certFile, r.keyFile)
    if err != nil {
        return err
    }
    r.mu.Lock()
    r.cert = &cert
    r.mu.Unlock()
    return nil
}

func (r *CertReloader) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    return r.cert, nil
}

func (r *CertReloader) Watch(ctx context.Context) {
    ticker := time.NewTicker(time.Hour)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            if err := r.reload(); err != nil {
                log.Printf("Failed to reload cert: %v", err)
            } else {
                log.Println("Certificate reloaded")
            }
        }
    }
}

// Использование
func main() {
    reloader, _ := NewCertReloader("cert.pem", "key.pem")
    go reloader.Watch(context.Background())

    server := &http.Server{
        TLSConfig: &tls.Config{
            GetCertificate: reloader.GetCertificate,
        },
    }
    server.ListenAndServeTLS("", "")
}
```

---

## Вопросы на собеседовании

1. **Разница между TLS 1.2 и TLS 1.3?**
   - TLS 1.3 быстрее (меньше round-trips)
   - Убраны устаревшие cipher suites
   - Обязательный forward secrecy
   - Зашифрованный handshake

2. **Что такое mTLS и когда его использовать?**
   - Mutual TLS - обе стороны предъявляют сертификаты
   - Service-to-service в микросервисах
   - Zero Trust архитектура
   - API для партнёров

3. **Как работает certificate pinning?**
   - Клиент проверяет fingerprint сертификата
   - Защита от MITM при компрометации CA
   - Сложнее ротация сертификатов

4. **Что такое forward secrecy?**
   - Компрометация ключа не раскрывает прошлые сессии
   - Ephemeral ключи для каждой сессии
   - ECDHE cipher suites

5. **Как организовать ротацию сертификатов?**
   - Cert-manager в Kubernetes
   - Автоматическое обновление Let's Encrypt
   - Hot reload в приложении
