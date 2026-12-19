# Go Banking Microservice

Backend สำหรับแอป Mobile Banking (Flutter) เขียนด้วย **Go + Gin**  
ออกแบบตาม **Clean Architecture**: `domain/` → `usecase/` → `infrastructure/` → `interfaces/http/`

ปัจจุบันใช้ **mock/in-memory repository** รอ backend จริง พร้อมเชื่อมต่อ Flutter ได้ทันที

---

## เริ่มต้นใช้งาน

```bash
# ติดตั้ง dependencies
go mod tidy

# สร้างไฟล์ .env จากตัวอย่าง
cp .env.example .env
# แก้ JWT_SECRET ตามต้องการใน .env

# รันเซิร์ฟเวอร์
go run ./cmd/server
```

เซิร์ฟเวอร์จะฟังที่พอร์ตจาก `SERVER_PORT` ใน `.env` (default `:8080`)

ตัวแปร environment สำคัญใน `.env`:

| ตัวแปร | ค่าเริ่มต้น | คำอธิบาย |
|--------|------------|----------|
| `SERVER_PORT` | `8080` | พอร์ตที่เซิร์ฟเวอร์ฟัง |
| `JWT_SECRET` | `(จำเป็น)` | คีย์ลับสำหรับลงชื่อ JWT |
| `JWT_EXPIRY_HOURS` | `24` | อายุของ token (ชั่วโมง) |
| `CORS_ORIGINS` | `*` | อนุญาต origin ใดเรียก API ได้ |

---

## API Endpoints

ฐาน path: `/api/v1`

### Auth

| Method | Path | คำอธิบาย | Auth |
|--------|------|----------|------|
| `POST` | `/auth/login` | เข้าสู่ระบบ คืน token + user | - |
| `POST` | `/auth/register` | สมัครสมาชิกใหม่ คืน token + user | - |
| `POST` | `/auth/logout` | ออกจากระบบ / ยกเลิก token ปัจจุบัน | Bearer |
| `GET` | `/auth/me` | ดูข้อมูลผู้ใช้ปัจจุบันจาก token | Bearer |

**ตัวอย่าง Login**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@bank.com","password":"123456"}'
```
ตอบกลับ:
```json
{
  "token": "eyJ...",
  "user": {"id":"user_001","name":"ทดสอบ ลูกค้า","email":"test@bank.com","phone":"0812345678"}
}
```

บัญชีทดสอบ (mock): `test@bank.com` / `123456`

### Banking

| Method | Path | คำอธิบาย | Auth |
|--------|------|----------|------|
| `GET` | `/banking/accounts` | ดึงรายชื่อบัญชีของผู้ใช้ | Bearer |
| `GET` | `/banking/accounts/{account_id}/transactions` | ดึงธุรกรรมของบัญชี | Bearer |
| `POST` | `/banking/transfers` | โอนเงิน | Bearer |

ส่ง token ใน header: `Authorization: Bearer <token>`

**ตัวอย่าง ดึงบัญชี**
```bash
curl -X GET http://localhost:8080/api/v1/banking/accounts \
  -H "Authorization: Bearer <token>"
```

**ตัวอย่าง โอนเงิน**
```bash
curl -X POST http://localhost:8080/api/v1/banking/transfers \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"from_account_id":"acc_001","to_account_number":"0987654321","amount":1000,"note":"ทดสอบโอน"}'
```

### Health check

```bash
GET /health  →  {"status":"ok"}
```

---

## โครงสร้างโค้ด (Clean Architecture)

```
internal/
├── domain/
│   ├── entities/          user, account, transaction + request/response
│   └── repositories/      interface ของ auth/repository, banking/repository
├── usecase/               business logic (auth, banking)
├── infrastructure/
│   ├── jwt/               JWT generate/validate (HS256)
│   └── repositories/      mock/in-memory implementation (รอ backend จริง)
└── interfaces/http/
    ├── handlers/          Gin handlers (auth, banking)
    ├── middleware/        JWT auth middleware
    └── router.go          เส้นทางทั้งหมด + CORS
```

---

## การนำไปต่อกับ Flutter (`F:\m_app`)

เมื่อ backend Go พร้อมจริง ให้แก้ไฟล์ใน Flutter ตามโครงสร้างที่วางไว้:

- `data/repositories/auth_repository_impl.dart` — แก้จาก mock เป็นเรียก `AuthRemoteDataSource` จริง
- `data/repositories/banking_repository_impl.dart` — แก้จาก mock เป็นเรียก `BankingRemoteDataSource` จริง
- `data/datasources/auth_remote_datasource.dart` — เรียก `POST /api/v1/auth/login`, `/auth/register`, `/auth/logout`, `GET /auth/me`
- `data/datasources/banking_remote_datasource.dart` — เรียก `GET /banking/accounts`, `GET /banking/accounts/{id}/transactions`, `POST /banking/transfers`

ส่ง header `Authorization: Bearer <token>` ในทุกเรียก banking API

---

## หมายเหตุ

- mock repository เก็บข้อมูลในหน่วยความจำ เมื่อรีสตาร์ทเซิร์ฟเวอร์ข้อมูลจะรีเซ็ต
- สำหรับ production ควรเปลี่ยน `JWT_SECRET`, ปิด `GIN_MODE=release`, และเชื่อมต่อฐานข้อมูลจริงแทน mock repository
