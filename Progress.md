# TIẾN TRÌNH

## LEVEL 0

Với mức độ này, app mới chỉ chạy được, chưa có bất kỳ cơ chế bảo mật nào và hoàn toàn không đáp ứng được đề tài.

Những nội dung cần được hoàn thành trong giai đoạn này:

### 1. Xây dựng kiến trúc tổng thể với Docker compose

Xây dựng 1 hệ thống backend microservices và 1 desktop frontend. Các service ảo hóa với Docker và quản lý bằng Docker compose. Trong [docker-compose.yaml](./backend/docker-compose.yaml), xây dựng các service và các vùng mạng theo sơ đồ bên dưới:

```
flowchart TB
    subgraph EXT["external_net — Bên ngoài backend"]
        APP["Desktop app"]
        STRIPE["Stripe API / Checkout<br/>Dịch vụ bên ngoài"]
    end

    subgraph HOST["Máy host backend"]
        API_PORT["Host port 3001"]
        DB_PORTS["Các cổng PostgreSQL trên host<br/>User: 5433 · Auth: 5434 · Product: 5435<br/>Order: 5436 · Payment: 5437"]
        CLI["Stripe CLI — chạy trên host<br/>Chuyển tiếp webhook khi phát triển local"]

        subgraph COMPOSE["Docker Compose — Mỗi service và DB là một container riêng"]
            subgraph DMZ["DMZ — Docker network"]
                NGINX["Nginx API Gateway<br/>Container port 80<br/>Kết nối DMZ + application_zone"]
            end

            subgraph APPLICATION["application_zone — Docker network | Các service Go kết nối thêm data_zone"]
                USER["User service<br/>REST + gRPC"]
                AUTH["Auth service<br/>REST + gRPC"]
                PRODUCT["Product service<br/>REST + gRPC"]
                ORDER["Order service<br/>REST + gRPC"]
                PAYMENT["Payment service<br/>REST + gRPC + webhook"]
            end

            subgraph DATA["data_zone — Docker network"]
                USER_DB[("User PostgreSQL<br/>user-db:5432")]
                AUTH_DB[("Auth PostgreSQL<br/>auth-db:5432")]
                PRODUCT_DB[("Product PostgreSQL<br/>product-db:5432")]
                ORDER_DB[("Order PostgreSQL<br/>order-db:5432")]
                PAYMENT_DB[("Payment PostgreSQL<br/>payment-db:5432")]
            end
        end
    end

    APP -->|"HTTP — host:3001"| API_PORT
    API_PORT -->|"Publish 3001:80"| NGINX

    NGINX -->|"HTTP REST /api/users"| USER
    NGINX -->|"HTTP REST /api/auth"| AUTH
    NGINX -->|"HTTP REST /api/products"| PRODUCT
    NGINX -->|"HTTP REST /api/orders"| ORDER
    NGINX -->|"HTTP REST /api/payments"| PAYMENT

    AUTH -->|"gRPC — Tra cứu người dùng"| USER
    ORDER -->|"gRPC — Kiểm tra sản phẩm, giá và tồn kho"| PRODUCT
    ORDER -->|"gRPC — Tạo thanh toán"| PAYMENT
    PAYMENT -->|"gRPC — Cập nhật trạng thái thanh toán"| ORDER

    USER -->|"PostgreSQL TCP 5432"| USER_DB
    AUTH -->|"PostgreSQL TCP 5432"| AUTH_DB
    PRODUCT -->|"PostgreSQL TCP 5432"| PRODUCT_DB
    ORDER -->|"PostgreSQL TCP 5432"| ORDER_DB
    PAYMENT -->|"PostgreSQL TCP 5432"| PAYMENT_DB

    DB_PORTS -.->|"5433:5432"| USER_DB
    DB_PORTS -.->|"5434:5432"| AUTH_DB
    DB_PORTS -.->|"5435:5432"| PRODUCT_DB
    DB_PORTS -.->|"5436:5432"| ORDER_DB
    DB_PORTS -.->|"5437:5432"| PAYMENT_DB

    PAYMENT -->|"HTTPS — Tạo Checkout Session"| STRIPE
    APP -->|"Mở Checkout URL trong trình duyệt — HTTPS"| STRIPE
    STRIPE -.->|"Webhook qua kết nối Stripe CLI"| CLI
    CLI -.->|"HTTP localhost:3001/api/payments/webhook"| API_PORT
    NGINX -->|"HTTP POST /api/payments/webhook"| PAYMENT

    classDef external fill:#eef2ff,stroke:#818cf8
    classDef gateway fill:#fff7ed,stroke:#fb923c
    classDef service fill:#f0fdfa,stroke:#2dd4bf
    classDef database fill:#f5f3ff,stroke:#a78bfa
    classDef hostAccess fill:#f0f9ff,stroke:#38bdf8
    class APP,STRIPE external
    class NGINX gateway
    class USER,AUTH,PRODUCT,ORDER,PAYMENT service
    class USER_DB,AUTH_DB,PRODUCT_DB,ORDER_DB,PAYMENT_DB database
    class API_PORT,DB_PORTS,CLI hostAccess
  
```

### 2. User service cơ bản

[User service](./backend/services/user/README.md) có các chức năng cơ bản như tạo User mới, lấy email, hashedPassword và role để thực hiện đăng nhập, tạo jwt.

### 3. Auth service cơ bản

[Auth service](./backend/services/auth/README.md) có các chức năng như Login, Logout, và Refresh access token. Đặc biệt là route Validate jwt để gọi từ api-gateway.

### 4. Product service cơ bản

[Product service](./backend/services/product/README.md) có các chức năng như thêm Products mới, lấy thông tin Products và có cơ chế Reverse stock khi làm việc với Order service và Payment servicce.

### 5. Order service cơ bản

[Order service](./backend/services/order/README.md) có các chức năng như tạo đơn hàng, 