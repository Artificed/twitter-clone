package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

type EntityData struct {
	EntityName      string
	EntityNameLower string
	PackagePath     string
}

func main() {
	var packagePath string

	rootCmd := &cobra.Command{
		Use:   "dddgen",
		Short: "Generate DDD layer files for a new entity",
		Long:  `A CLI tool to generate Domain-Driven Design layer files for a new entity`,
	}

	generateCmd := &cobra.Command{
		Use:   "generate [entityName]",
		Short: "Generate DDD layers for the given entity name",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			entityName := args[0]
			generateDDDLayers(entityName, packagePath)
		},
	}

	generateCmd.Flags().StringVarP(&packagePath, "package", "p", "github.com/Acad600-TPA/WEB-PL-242", "Base package path for imports")
	rootCmd.AddCommand(generateCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func generateDDDLayers(entityName, packagePath string) {
	data := EntityData{
		EntityName:      strings.Title(entityName),
		EntityNameLower: strings.ToLower(entityName),
		PackagePath:     packagePath,
	}

	// Create directories
	directories := []string{
		filepath.Join("internal/domain/models"),
		filepath.Join("internal/domain/repositories"),
		filepath.Join("internal/domain/services"),
		filepath.Join("internal/application/handlers"),
		filepath.Join("internal/application/services"),
		filepath.Join("internal/infrastructure/repositories"),
	}

	for _, dir := range directories {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Printf("Error creating directory %s: %v\n", dir, err)
			return
		}
	}

	// Generate files
	templates := map[string]string{
		filepath.Join("internal/domain/models", strings.ToLower(entityName)+".go"):                                domainModelTemplate,
		filepath.Join("internal/domain/repositories", strings.ToLower(entityName)+"_repository.go"):               domainRepositoryInterfaceTemplate,
		filepath.Join("internal/domain/services", strings.ToLower(entityName)+"_service.go"):                      domainServiceInterfaceTemplate,
		filepath.Join("internal/application/services", strings.ToLower(entityName)+"_service.go"):                 applicationServiceTemplate,
		filepath.Join("internal/application/handlers", strings.ToLower(entityName)+"_handler.go"):                 applicationHandlerTemplate,
		filepath.Join("internal/infrastructure/repositories", strings.ToLower(entityName)+"_repository.go"):       infrastructureRepositoryTemplate,
		filepath.Join("internal/infrastructure/repositories", strings.ToLower(entityName)+"_repository_cache.go"): infrastructureRepositoryCacheTemplate,
	}

	for filePath, templateContent := range templates {
		if err := generateFile(filePath, templateContent, data); err != nil {
			fmt.Printf("Error generating file %s: %v\n", filePath, err)
			return
		}
		fmt.Printf("Generated %s\n", filePath)
	}

	fmt.Printf("\nSuccessfully generated all DDD layers for %s entity!\n", data.EntityName)
}

func generateFile(filePath, templateContent string, data EntityData) error {
	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Create file
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Parse and execute template
	tmpl, err := template.New(filepath.Base(filePath)).Parse(templateContent)
	if err != nil {
		return err
	}

	return tmpl.Execute(file, data)
}

// Templates for each file type
const domainModelTemplate = `package models

import (
	"time"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type {{.EntityName}} struct {
	ID        uuid.UUID ` + "`json:\"id\" gorm:\"primary_key;type:uuid;\"`" + `
	Title     string    ` + "`json:\"title\"`" + `
	Content   string    ` + "`json:\"content\"`" + `
	CreatedAt time.Time ` + "`json:\"createdAt\"`" + `
	UpdatedAt time.Time ` + "`json:\"updatedAt\"`" + `
}

func ({{.EntityNameLower}} *{{.EntityName}}) BeforeCreate(tx *gorm.DB) (err error) {
	{{.EntityNameLower}}.ID = uuid.New()
	return
}
`

const domainRepositoryInterfaceTemplate = `package repositories

import "{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/models"

type {{.EntityName}}Repository interface {
	Find{{.EntityName}}ByID(id string) (*models.{{.EntityName}}, error)
	FindAll{{.EntityName}}s() ([]*models.{{.EntityName}}, error)
	Create{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error
	Update{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error
	Delete{{.EntityName}}(id string) error
}
`

const domainServiceInterfaceTemplate = `package services

import "{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/models"

type {{.EntityName}}Service interface {
	Find{{.EntityName}}ByID(id string) (*models.{{.EntityName}}, error)
	FindAll{{.EntityName}}s() ([]*models.{{.EntityName}}, error)
	Create{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error
	Update{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error
	Delete{{.EntityName}}(id string) error
}
`

const applicationServiceTemplate = `package services

import (
	"errors"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/models"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/repositories"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type {{.EntityName}}Service struct {
	{{.EntityNameLower}}Repository repositories.{{.EntityName}}Repository
}

func New{{.EntityName}}Service({{.EntityNameLower}}Repository repositories.{{.EntityName}}Repository) services.{{.EntityName}}Service {
	return &{{.EntityName}}Service{
		{{.EntityNameLower}}Repository: {{.EntityNameLower}}Repository,
	}
}

func (s *{{.EntityName}}Service) Find{{.EntityName}}ByID(id string) (*models.{{.EntityName}}, error) {
	if id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "{{.EntityName}} ID cannot be empty")
	}
	
	{{.EntityNameLower}}, err := s.{{.EntityNameLower}}Repository.Find{{.EntityName}}ByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "{{.EntityName}} with ID %s not found", id)
		}
		return nil, status.Errorf(codes.Internal, "Failed to retrieve {{.EntityNameLower}} due to an internal error")
	}
	
	return {{.EntityNameLower}}, nil
}

func (s *{{.EntityName}}Service) FindAll{{.EntityName}}s() ([]*models.{{.EntityName}}, error) {
	{{.EntityNameLower}}s, err := s.{{.EntityNameLower}}Repository.FindAll{{.EntityName}}s()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to retrieve {{.EntityNameLower}}s due to an internal error")
	}
	
	return {{.EntityNameLower}}s, nil
}

func (s *{{.EntityName}}Service) Create{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error {
	if {{.EntityNameLower}} == nil {
		return status.Errorf(codes.InvalidArgument, "{{.EntityName}} cannot be nil")
	}
	
	err := s.{{.EntityNameLower}}Repository.Create{{.EntityName}}({{.EntityNameLower}})
	if err != nil {
		return status.Errorf(codes.Internal, "Failed to create {{.EntityNameLower}} due to an internal error")
	}
	
	return nil
}

func (s *{{.EntityName}}Service) Update{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error {
	if {{.EntityNameLower}} == nil {
		return status.Errorf(codes.InvalidArgument, "{{.EntityName}} cannot be nil")
	}
	
	err := s.{{.EntityNameLower}}Repository.Update{{.EntityName}}({{.EntityNameLower}})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return status.Errorf(codes.NotFound, "{{.EntityName}} with ID %s not found", {{.EntityNameLower}}.ID)
		}
		return status.Errorf(codes.Internal, "Failed to update {{.EntityNameLower}} due to an internal error")
	}
	
	return nil
}

func (s *{{.EntityName}}Service) Delete{{.EntityName}}(id string) error {
	if id == "" {
		return status.Errorf(codes.InvalidArgument, "{{.EntityName}} ID cannot be empty")
	}
	
	err := s.{{.EntityNameLower}}Repository.Delete{{.EntityName}}(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return status.Errorf(codes.NotFound, "{{.EntityName}} with ID %s not found", id)
		}
		return status.Errorf(codes.Internal, "Failed to delete {{.EntityNameLower}} due to an internal error")
	}
	
	return nil
}
`

const applicationHandlerTemplate = `package handlers

import (
	"context"
	pb "{{.PackagePath}}/proto/{{.EntityNameLower}}"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/models"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/services"
	"github.com/google/uuid"
)

type {{.EntityNameLower}}Handler struct {
	pb.Unimplemented{{.EntityName}}ServiceServer
	{{.EntityNameLower}}Service services.{{.EntityName}}Service
}

func New{{.EntityName}}Handler({{.EntityNameLower}}Service services.{{.EntityName}}Service) *{{.EntityNameLower}}Handler {
	return &{{.EntityNameLower}}Handler{
		{{.EntityNameLower}}Service: {{.EntityNameLower}}Service,
	}
}

func (h *{{.EntityNameLower}}Handler) Find{{.EntityName}}ByID(ctx context.Context, req *pb.Find{{.EntityName}}ByIDRequest) (*pb.Find{{.EntityName}}ByIDResponse, error) {
	{{.EntityNameLower}}, err := h.{{.EntityNameLower}}Service.Find{{.EntityName}}ByID(req.Id)
	if err != nil {
		return nil, err
	}
	
	pb{{.EntityName}} := &pb.{{.EntityName}}{
		Id:      {{.EntityNameLower}}.ID.String(),
		Title:   {{.EntityNameLower}}.Title,
		Content: {{.EntityNameLower}}.Content,
	}
	
	return &pb.Find{{.EntityName}}ByIDResponse{
		{{.EntityName}}: pb{{.EntityName}},
	}, nil
}

func (h *{{.EntityNameLower}}Handler) FindAll{{.EntityName}}s(ctx context.Context, req *pb.FindAll{{.EntityName}}sRequest) (*pb.FindAll{{.EntityName}}sResponse, error) {
	{{.EntityNameLower}}s, err := h.{{.EntityNameLower}}Service.FindAll{{.EntityName}}s()
	if err != nil {
		return nil, err
	}
	
	pb{{.EntityName}}s := make([]*pb.{{.EntityName}}, len({{.EntityNameLower}}s))
	for i, {{.EntityNameLower}} := range {{.EntityNameLower}}s {
		pb{{.EntityName}}s[i] = &pb.{{.EntityName}}{
			Id:      {{.EntityNameLower}}.ID.String(),
			Title:   {{.EntityNameLower}}.Title,
			Content: {{.EntityNameLower}}.Content,
		}
	}
	
	return &pb.FindAll{{.EntityName}}sResponse{
		{{.EntityName}}s: pb{{.EntityName}}s,
	}, nil
}

func (h *{{.EntityNameLower}}Handler) Create{{.EntityName}}(ctx context.Context, req *pb.Create{{.EntityName}}Request) (*pb.Create{{.EntityName}}Response, error) {
	{{.EntityNameLower}} := &models.{{.EntityName}}{
		Title:   req.{{.EntityName}}.Title,
		Content: req.{{.EntityName}}.Content,
	}
	
	err := h.{{.EntityNameLower}}Service.Create{{.EntityName}}({{.EntityNameLower}})
	if err != nil {
		return nil, err
	}
	
	return &pb.Create{{.EntityName}}Response{
		Id: {{.EntityNameLower}}.ID.String(),
	}, nil
}

func (h *{{.EntityNameLower}}Handler) Update{{.EntityName}}(ctx context.Context, req *pb.Update{{.EntityName}}Request) (*pb.Update{{.EntityName}}Response, error) {
	id, err := uuid.Parse(req.{{.EntityName}}.Id)
	if err != nil {
		return nil, err
	}
	
	{{.EntityNameLower}} := &models.{{.EntityName}}{
		ID:      id,
		Title:   req.{{.EntityName}}.Title,
		Content: req.{{.EntityName}}.Content,
	}
	
	err = h.{{.EntityNameLower}}Service.Update{{.EntityName}}({{.EntityNameLower}})
	if err != nil {
		return nil, err
	}
	
	return &pb.Update{{.EntityName}}Response{
		Success: true,
	}, nil
}

func (h *{{.EntityNameLower}}Handler) Delete{{.EntityName}}(ctx context.Context, req *pb.Delete{{.EntityName}}Request) (*pb.Delete{{.EntityName}}Response, error) {
	err := h.{{.EntityNameLower}}Service.Delete{{.EntityName}}(req.Id)
	if err != nil {
		return nil, err
	}
	
	return &pb.Delete{{.EntityName}}Response{
		Success: true,
	}, nil
}
`

const infrastructureRepositoryTemplate = `package repositories

import (
	"github.com/google/uuid"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/models"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/repositories"
	"gorm.io/gorm"
)

type {{.EntityNameLower}}Repository struct {
	db *gorm.DB
}

func New{{.EntityName}}Repository(db *gorm.DB) repositories.{{.EntityName}}Repository {
	return &{{.EntityNameLower}}Repository{
		db: db,
	}
}

func (r *{{.EntityNameLower}}Repository) Find{{.EntityName}}ByID(id string) (*models.{{.EntityName}}, error) {
	var {{.EntityNameLower}} models.{{.EntityName}}
	
	uuid, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}
	
	result := r.db.Where("id = ?", uuid).First(&{{.EntityNameLower}})
	if result.Error != nil {
		return nil, result.Error
	}
	
	return &{{.EntityNameLower}}, nil
}

func (r *{{.EntityNameLower}}Repository) FindAll{{.EntityName}}s() ([]*models.{{.EntityName}}, error) {
	var {{.EntityNameLower}}s []*models.{{.EntityName}}
	
	result := r.db.Find(&{{.EntityNameLower}}s)
	if result.Error != nil {
		return nil, result.Error
	}
	
	return {{.EntityNameLower}}s, nil
}

func (r *{{.EntityNameLower}}Repository) Create{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error {
	result := r.db.Create({{.EntityNameLower}})
	return result.Error
}

func (r *{{.EntityNameLower}}Repository) Update{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error {
	result := r.db.Save({{.EntityNameLower}})
	return result.Error
}

func (r *{{.EntityNameLower}}Repository) Delete{{.EntityName}}(id string) error {
	uuid, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	
	result := r.db.Delete(&models.{{.EntityName}}{}, uuid)
	return result.Error
}
`

const infrastructureRepositoryCacheTemplate = `package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/models"
	"{{.PackagePath}}/services/{{.EntityNameLower}}-service/internal/domain/repositories"
	"github.com/redis/go-redis/v9"
)

type {{.EntityNameLower}}RepositoryCache struct {
	{{.EntityNameLower}}Repository repositories.{{.EntityName}}Repository
	redis          *redis.Client
}

func New{{.EntityName}}RepositoryCache({{.EntityNameLower}}Repository repositories.{{.EntityName}}Repository, redis *redis.Client) repositories.{{.EntityName}}Repository {
	return &{{.EntityNameLower}}RepositoryCache{
		{{.EntityNameLower}}Repository: {{.EntityNameLower}}Repository,
		redis:          redis,
	}
}

func (c *{{.EntityNameLower}}RepositoryCache) Find{{.EntityName}}ByID(id string) (*models.{{.EntityName}}, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("{{.EntityNameLower}}:id:%s", id)
	
	// Try to get from cache
	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var {{.EntityNameLower}} models.{{.EntityName}}
		if json.Unmarshal([]byte(value), &{{.EntityNameLower}}) == nil {
			return &{{.EntityNameLower}}, nil
		}
	}
	
	// Get from repository
	{{.EntityNameLower}}, err := c.{{.EntityNameLower}}Repository.Find{{.EntityName}}ByID(id)
	if err != nil {
		return nil, err
	}
	
	// Cache the result
	data, _ := json.Marshal({{.EntityNameLower}})
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
	
	return {{.EntityNameLower}}, nil
}

func (c *{{.EntityNameLower}}RepositoryCache) FindAll{{.EntityName}}s() ([]*models.{{.EntityName}}, error) {
	ctx := context.Background()
	cacheKey := "{{.EntityNameLower}}:all"
	
	// Try to get from cache
	value, err := c.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var {{.EntityNameLower}}s []*models.{{.EntityName}}
		if json.Unmarshal([]byte(value), &{{.EntityNameLower}}s) == nil {
			return {{.EntityNameLower}}s, nil
		}
	}
	
	// Get from repository
	{{.EntityNameLower}}s, err := c.{{.EntityNameLower}}Repository.FindAll{{.EntityName}}s()
	if err != nil {
		return nil, err
	}
	
	// Cache the result
	data, _ := json.Marshal({{.EntityNameLower}}s)
	c.redis.Set(ctx, cacheKey, data, 1*time.Hour) // Shorter TTL for collections
	
	return {{.EntityNameLower}}s, nil
}

func (c *{{.EntityNameLower}}RepositoryCache) Create{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error {
	err := c.{{.EntityNameLower}}Repository.Create{{.EntityName}}({{.EntityNameLower}})
	if err != nil {
		return err
	}
	
	// Invalidate cache
	ctx := context.Background()
	c.redis.Del(ctx, "{{.EntityNameLower}}:all")
	
	// Cache the new entity
	data, _ := json.Marshal({{.EntityNameLower}})
	cacheKey := fmt.Sprintf("{{.EntityNameLower}}:id:%s", {{.EntityNameLower}}.ID.String())
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
	
	return nil
}

func (c *{{.EntityNameLower}}RepositoryCache) Update{{.EntityName}}({{.EntityNameLower}} *models.{{.EntityName}}) error {
	err := c.{{.EntityNameLower}}Repository.Update{{.EntityName}}({{.EntityNameLower}})
	if err != nil {
		return err
	}
	
	// Invalidate cache
	ctx := context.Background()
	cacheKey := fmt.Sprintf("{{.EntityNameLower}}:id:%s", {{.EntityNameLower}}.ID.String())
	c.redis.Del(ctx, cacheKey)
	c.redis.Del(ctx, "{{.EntityNameLower}}:all")
	
	// Update cache
	data, _ := json.Marshal({{.EntityNameLower}})
	c.redis.Set(ctx, cacheKey, data, 24*time.Hour)
	
	return nil
}

func (c *{{.EntityNameLower}}RepositoryCache) Delete{{.EntityName}}(id string) error {
	err := c.{{.EntityNameLower}}Repository.Delete{{.EntityName}}(id)
	if err != nil {
		return err
	}
	
	// Invalidate cache
	ctx := context.Background()
	cacheKey := fmt.Sprintf("{{.EntityNameLower}}:id:%s", id)
	c.redis.Del(ctx, cacheKey)
	c.redis.Del(ctx, "{{.EntityNameLower}}:all")
	
	return nil
}
`
