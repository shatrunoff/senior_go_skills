# gRPC

## Protocol Buffers

### Определение сервиса

```protobuf
// api/proto/user/v1/user.proto
syntax = "proto3";

package user.v1;

option go_package = "github.com/example/api/user/v1;userv1";

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";

service UserService {
    // Unary
    rpc GetUser(GetUserRequest) returns (User);
    rpc CreateUser(CreateUserRequest) returns (User);
    rpc UpdateUser(UpdateUserRequest) returns (User);
    rpc DeleteUser(DeleteUserRequest) returns (google.protobuf.Empty);
    
    // Server streaming
    rpc ListUsers(ListUsersRequest) returns (stream User);
    
    // Client streaming
    rpc CreateUsers(stream CreateUserRequest) returns (CreateUsersResponse);
    
    // Bidirectional streaming
    rpc Chat(stream ChatMessage) returns (stream ChatMessage);
}

message User {
    string id = 1;
    string email = 2;
    string name = 3;
    UserStatus status = 4;
    google.protobuf.Timestamp created_at = 5;
}

message GetUserRequest {
    string id = 1;
}

message CreateUserRequest {
    string email = 1;
    string name = 2;
}

message ListUsersRequest {
    int32 page_size = 1;
    string page_token = 2;
    string filter = 3;  // e.g., "status=active"
}

message UpdateUserRequest {
    string id = 1;
    optional string email = 2;
    optional string name = 3;
}

message DeleteUserRequest {
    string id = 1;
}

message CreateUsersResponse {
    int32 created_count = 1;
}

message ChatMessage {
    string user_id = 1;
    string content = 2;
    google.protobuf.Timestamp timestamp = 3;
}

enum UserStatus {
    USER_STATUS_UNSPECIFIED = 0;
    USER_STATUS_ACTIVE = 1;
    USER_STATUS_INACTIVE = 2;
    USER_STATUS_BANNED = 3;
}
```

### Генерация кода

```bash
# Установка
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Генерация
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       api/proto/user/v1/user.proto
```

## Server

```go
package main

import (
    "context"
    "net"
    
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    
    pb "github.com/example/api/user/v1"
)

type userServer struct {
    pb.UnimplementedUserServiceServer
    service *UserService
}

// Unary RPC
func (s *userServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    if req.Id == "" {
        return nil, status.Error(codes.InvalidArgument, "id is required")
    }
    
    user, err := s.service.GetByID(ctx, req.Id)
    if err != nil {
        if errors.Is(err, ErrNotFound) {
            return nil, status.Error(codes.NotFound, "user not found")
        }
        return nil, status.Error(codes.Internal, "internal error")
    }
    
    return toProto(user), nil
}

func (s *userServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
    user, err := s.service.Create(ctx, req.Email, req.Name)
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }
    return toProto(user), nil
}

// Server streaming
func (s *userServer) ListUsers(req *pb.ListUsersRequest, stream pb.UserService_ListUsersServer) error {
    users, err := s.service.List(stream.Context(), req.PageSize, req.PageToken)
    if err != nil {
        return status.Error(codes.Internal, err.Error())
    }
    
    for _, user := range users {
        if err := stream.Send(toProto(user)); err != nil {
            return err
        }
    }
    
    return nil
}

// Client streaming
func (s *userServer) CreateUsers(stream pb.UserService_CreateUsersServer) error {
    var count int32
    
    for {
        req, err := stream.Recv()
        if err == io.EOF {
            return stream.SendAndClose(&pb.CreateUsersResponse{
                CreatedCount: count,
            })
        }
        if err != nil {
            return err
        }
        
        _, err = s.service.Create(stream.Context(), req.Email, req.Name)
        if err != nil {
            return status.Error(codes.Internal, err.Error())
        }
        count++
    }
}

// Bidirectional streaming
func (s *userServer) Chat(stream pb.UserService_ChatServer) error {
    for {
        msg, err := stream.Recv()
        if err == io.EOF {
            return nil
        }
        if err != nil {
            return err
        }
        
        // Echo back
        response := &pb.ChatMessage{
            UserId:    "server",
            Content:   "Received: " + msg.Content,
            Timestamp: timestamppb.Now(),
        }
        
        if err := stream.Send(response); err != nil {
            return err
        }
    }
}

func main() {
    lis, _ := net.Listen("tcp", ":50051")
    
    server := grpc.NewServer()
    pb.RegisterUserServiceServer(server, &userServer{})
    
    server.Serve(lis)
}
```

## Client

```go
func main() {
    conn, err := grpc.Dial("localhost:50051",
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()
    
    client := pb.NewUserServiceClient(conn)
    
    // Unary
    user, err := client.GetUser(context.Background(), &pb.GetUserRequest{Id: "123"})
    
    // Server streaming
    stream, err := client.ListUsers(context.Background(), &pb.ListUsersRequest{PageSize: 10})
    for {
        user, err := stream.Recv()
        if err == io.EOF {
            break
        }
        fmt.Println(user)
    }
    
    // Client streaming
    createStream, _ := client.CreateUsers(context.Background())
    for _, u := range usersToCreate {
        createStream.Send(&pb.CreateUserRequest{Email: u.Email, Name: u.Name})
    }
    response, _ := createStream.CloseAndRecv()
    
    // Bidirectional
    chatStream, _ := client.Chat(context.Background())
    go func() {
        for {
            msg, _ := chatStream.Recv()
            fmt.Println("Received:", msg.Content)
        }
    }()
    chatStream.Send(&pb.ChatMessage{Content: "Hello"})
}
```

## Interceptors (Middleware)

```go
// Unary interceptor
func loggingUnaryInterceptor(
    ctx context.Context,
    req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (interface{}, error) {
    start := time.Now()
    
    resp, err := handler(ctx, req)
    
    log.Printf("method=%s duration=%s error=%v",
        info.FullMethod, time.Since(start), err)
    
    return resp, err
}

// Stream interceptor
func loggingStreamInterceptor(
    srv interface{},
    ss grpc.ServerStream,
    info *grpc.StreamServerInfo,
    handler grpc.StreamHandler,
) error {
    start := time.Now()
    
    err := handler(srv, ss)
    
    log.Printf("stream=%s duration=%s error=%v",
        info.FullMethod, time.Since(start), err)
    
    return err
}

// Использование
server := grpc.NewServer(
    grpc.UnaryInterceptor(loggingUnaryInterceptor),
    grpc.StreamInterceptor(loggingStreamInterceptor),
)

// Или chain
server := grpc.NewServer(
    grpc.ChainUnaryInterceptor(
        loggingUnaryInterceptor,
        authUnaryInterceptor,
        recoveryUnaryInterceptor,
    ),
)
```

## Error Handling

```go
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// Создание ошибки
status.Error(codes.NotFound, "user not found")
status.Errorf(codes.InvalidArgument, "invalid id: %s", id)

// С деталями
st := status.New(codes.InvalidArgument, "validation failed")
st, _ = st.WithDetails(&errdetails.BadRequest{
    FieldViolations: []*errdetails.BadRequest_FieldViolation{
        {Field: "email", Description: "invalid format"},
    },
})
return nil, st.Err()

// Проверка на клиенте
if st, ok := status.FromError(err); ok {
    switch st.Code() {
    case codes.NotFound:
        // handle not found
    case codes.InvalidArgument:
        // handle validation
    }
}
```

## gRPC Codes

```go
codes.OK                 // 0 — успех
codes.Canceled           // 1 — отменено клиентом
codes.Unknown            // 2 — неизвестная ошибка
codes.InvalidArgument    // 3 — неверный аргумент
codes.DeadlineExceeded   // 4 — таймаут
codes.NotFound           // 5 — не найдено
codes.AlreadyExists      // 6 — уже существует
codes.PermissionDenied   // 7 — нет прав
codes.ResourceExhausted  // 8 — rate limit
codes.FailedPrecondition // 9 — precondition failed
codes.Aborted            // 10 — конфликт
codes.OutOfRange         // 11 — вне диапазона
codes.Unimplemented      // 12 — не реализовано
codes.Internal           // 13 — внутренняя ошибка
codes.Unavailable        // 14 — сервис недоступен
codes.DataLoss           // 15 — потеря данных
codes.Unauthenticated    // 16 — не аутентифицирован
```

## Metadata (Headers)

```go
// Server — получение
func (s *userServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if ok {
        if values := md.Get("authorization"); len(values) > 0 {
            token := values[0]
        }
    }
    // ...
}

// Server — отправка
grpc.SetHeader(ctx, metadata.Pairs("x-custom-header", "value"))
grpc.SetTrailer(ctx, metadata.Pairs("x-request-id", requestID))

// Client — отправка
ctx := metadata.AppendToOutgoingContext(ctx,
    "authorization", "Bearer "+token,
)
client.GetUser(ctx, req)

// Client — получение
var header, trailer metadata.MD
resp, err := client.GetUser(ctx, req,
    grpc.Header(&header),
    grpc.Trailer(&trailer),
)
```

## Senior Tips

1. Версионируй proto: `package user.v1`
2. Используй `optional` для nullable полей
3. Enum начинай с `_UNSPECIFIED = 0`
4. Interceptors для cross-cutting concerns
5. Deadline propagation через context
6. Health check: `grpc.health.v1.Health`
