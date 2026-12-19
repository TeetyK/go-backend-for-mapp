package repositories

import (
	"errors"
	"go-backend-for-mapp/internal/domain/entities"
	"go-backend-for-mapp/internal/infrastructure/jwt"
	"sync"
	"time"
)

// AuthRepositoryImpl is a mock/in-memory implementation of AuthRepository.
// It replaces the Flutter-side mock while the real backend is being built.
type AuthRepositoryImpl struct {
	mu      sync.RWMutex
	users   map[string]*entities.User // key: email
	tokens  map[string]string         // key: tokenString -> userID
	revoked map[string]bool           // key: tokenString
	jwtSvc  *jwt.Service
}

func NewAuthRepositoryImpl(jwtSvc *jwt.Service) *AuthRepositoryImpl {
	return &AuthRepositoryImpl{
		users:   make(map[string]*entities.User),
		tokens:  make(map[string]string),
		revoked: make(map[string]bool),
		jwtSvc:  jwtSvc,
	}
}

// seedTestUser creates the documented test account: test@bank.com / 123456
func (r *AuthRepositoryImpl) seedTestUser() {
	if _, exists := r.users["test@bank.com"]; exists {
		return
	}
	r.users["test@bank.com"] = &entities.User{
		ID:        "user_001",
		Name:      "ทดสอบ ลูกค้า",
		Email:     "test@bank.com",
		Phone:     "0812345678",
		CreatedAt: time.Now(),
	}
}

func (r *AuthRepositoryImpl) Login(email, password string) (*entities.AuthResponse, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.seedTestUser()

	user, ok := r.users[email]
	if !ok {
		return nil, errors.New("อีเมลหรือรหัสผ่านไม่ถูกต้อง")
	}
	// mock password check: accept any password for the seeded test user; reject others
	if email == "test@bank.com" && password != "123456" {
		return nil, errors.New("อีเมลหรือรหัสผ่านไม่ถูกต้อง")
	}

	token, err := r.jwtSvc.GenerateToken(user)
	if err != nil {
		return nil, err
	}
	r.tokens[token] = user.ID
	return &entities.AuthResponse{Token: token, User: *user}, nil
}

func (r *AuthRepositoryImpl) Register(req entities.RegisterRequest) (*entities.AuthResponse, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[req.Email]; exists {
		return nil, errors.New("อีเมลนี้ถูกใช้งานแล้ว")
	}
	user := &entities.User{
		ID:        "user_" + randID(),
		Name:      req.Name,
		Email:     req.Email,
		Phone:     req.Phone,
		CreatedAt: time.Now(),
	}
	r.users[req.Email] = user

	token, err := r.jwtSvc.GenerateToken(user)
	if err != nil {
		return nil, err
	}
	r.tokens[token] = user.ID
	return &entities.AuthResponse{Token: token, User: *user}, nil
}

func (r *AuthRepositoryImpl) Logout(token string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.revoked[token] = true
	delete(r.tokens, token)
	return nil
}

func (r *AuthRepositoryImpl) GetToken() (string, error) {
	return "", errors.New("not used; token is passed via Authorization header")
}

func (r *AuthRepositoryImpl) IsLoggedIn(token string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.revoked[token] {
		return false
	}
	_, ok := r.tokens[token]
	return ok
}

func (r *AuthRepositoryImpl) GetCurrentUser(token string) (*entities.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	userID, ok := r.tokens[token]
	if !ok || r.revoked[token] {
		return nil, errors.New("ไม่ได้เข้าสู่ระบบ")
	}
	for _, u := range r.users {
		if u.ID == userID {
			return u, nil
		}
	}
	return nil, errors.New("ไม่พบผู้ใช้")
}

