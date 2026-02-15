# Arquitectura del Proyecto — Blog API REST en Go con MongoDB

## Resumen

API REST en Go para un blog con soporte de posts, comentarios, categorías, tags y usuarios. Usa **Gin** como framework HTTP, el driver oficial de MongoDB (`mongo-driver/v2`) y `bcrypt` para hashing de contraseñas. Implementa el **patrón Repository** para desacoplar la lógica de negocio del acceso a datos.

## Estructura de directorios

```
blog/
├── cmd/app/                        # Punto de entrada de la aplicación
│   ├── main.go                     # Arranque: crea repos, handlers y servidor
│   ├── handlers/                   # Handlers HTTP (structs con repositorios inyectados)
│   │   ├── post.go                 # PostHandler: List, GetBySlug, Create
│   │   ├── user.go                 # UserHandler: List, Create
│   │   ├── comment.go              # CommentHandler: ListByPost, Create
│   │   ├── category.go             # CategoryHandler: List, Create
│   │   └── tag.go                  # TagHandler: List, Create
│   └── routes/
│       └── routes.go               # Definición de rutas, recibe handlers ya construidos
├── internal/                       # Código privado de la app
│   ├── middleware/                  # Capa de middleware
│   │   ├── values.go               # Inyecta TraceID en el contexto de cada request
│   │   ├── request_logger.go       # Log de peticiones HTTP (método, path, status, latencia)
│   │   └── auth.go                 # Autenticación via Bearer token
│   ├── sys/                        # Infraestructura / código de sistema
│   │   ├── app/
│   │   │   ├── app.go              # Inicialización del logger
│   │   │   └── values.go           # Struct Values (TraceID, UserID) y clave de contexto
│   │   └── db/
│   │       └── mongo.go            # Conexión a MongoDB (Init, Close, Database)
│   │
│   ├── post/                       # Dominio de posts
│   │   ├── model.go                # Modelo Post (title, slug, content, status, tags...)
│   │   └── repository.go           # Interface Repository (contrato)
│   ├── user/                       # Dominio de usuarios
│   │   ├── model.go                # Modelo User (name, email, password_hash, bio, avatar)
│   │   └── repository.go           # Interface Repository (contrato)
│   ├── comment/                    # Dominio de comentarios
│   │   ├── model.go                # Modelo Comment (post_id, author_id, content)
│   │   └── repository.go           # Interface Repository (contrato)
│   ├── category/                   # Dominio de categorías
│   │   ├── model.go                # Modelo Category (name, slug, description)
│   │   └── repository.go           # Interface Repository (contrato)
│   ├── tag/                        # Dominio de tags
│   │   ├── model.go                # Modelo Tag (name, slug)
│   │   └── repository.go           # Interface Repository (contrato)
│   └── storage/                    # Implementaciones de repositorios
│       └── mongo/                  # Implementación para MongoDB
│           ├── post.go             # PostRepo: implementa post.Repository
│           ├── user.go             # UserRepo: implementa user.Repository
│           ├── comment.go          # CommentRepo: implementa comment.Repository
│           ├── category.go         # CategoryRepo: implementa category.Repository
│           └── tag.go              # TagRepo: implementa tag.Repository
├── go.mod                          # Definición del módulo Go
└── go.sum                          # Checksums de dependencias
```

## Patrón Repository

### Qué es

El patrón Repository agrega una capa de abstracción entre la lógica de negocio y el acceso a datos. Se define una **interfaz** (contrato) en el paquete de dominio y una **implementación concreta** en un paquete separado.

### Cómo se aplica en este proyecto

```
┌─────────────────────────────────────────────────────────┐
│  Handler (cmd/app/handlers/)                            │
│  Depende de la INTERFAZ del repositorio                 │
│                                                         │
│  type PostHandler struct {                              │
│      Repo post.Repository  ← interfaz, no implementación│
│  }                                                      │
└─────────────────────┬───────────────────────────────────┘
                      │ usa
┌─────────────────────▼───────────────────────────────────┐
│  Interfaz (internal/{dominio}/repository.go)            │
│                                                         │
│  type Repository interface {                            │
│      List(ctx context.Context) ([]Post, error)          │
│      GetBySlug(ctx context.Context, slug string) (...)  │
│      Create(ctx context.Context, p *Post) error         │
│  }                                                      │
└─────────────────────▲───────────────────────────────────┘
                      │ implementa
┌─────────────────────┴───────────────────────────────────┐
│  Implementación MongoDB (internal/storage/mongo/)       │
│                                                         │
│  type PostRepo struct {                                 │
│      col *mongo.Collection                              │
│  }                                                      │
│                                                         │
│  func (r *PostRepo) List(ctx ...) ([]post.Post, ...) {  │
│      cur, err := r.col.Find(ctx, ...)                   │
│  }                                                      │
└─────────────────────────────────────────────────────────┘
```

### Cableado (Wiring) en main.go

El `main.go` es el único lugar que conoce la implementación concreta. Crea los repositorios y los inyecta en los handlers:

```go
// Crear repositorios (implementación MongoDB)
postRepo := storage.NewPostRepo(database)
userRepo := storage.NewUserRepo(database)

// Inyectar en handlers (dependen de la interfaz)
h := routes.Handlers{
    Post: &handlers.PostHandler{Repo: postRepo},
    User: &handlers.UserHandler{Repo: userRepo},
}
```

### Ventajas

- **Testeable**: Se puede crear un mock del repositorio para tests sin necesitar MongoDB.
- **Intercambiable**: Migrar de MongoDB a PostgreSQL solo requiere crear `internal/storage/postgres/` con nuevas implementaciones.
- **Desacoplado**: Los handlers y la lógica de negocio dependen de interfaces, no del driver de base de datos.

## Modelos de datos

### Relaciones

```
User  1──────N  Post
User  1──────N  Comment
Post  1──────N  Comment
Post  N──────1  Category
Post  N──────N  Tag (via campo []string)
```

### Post

| Campo       | Tipo          | Descripción                          |
|-------------|---------------|--------------------------------------|
| ID          | ObjectID      | Identificador único                  |
| Title       | string        | Título del post                      |
| Slug        | string        | URL amigable (ej: `mi-primer-post`)  |
| Content     | string        | Contenido completo                   |
| Excerpt     | string        | Resumen/extracto                     |
| AuthorID    | ObjectID      | Referencia al usuario autor          |
| CategoryID  | ObjectID      | Referencia a la categoría            |
| Tags        | []string      | Lista de tags asociados              |
| Status      | string        | `draft` o `published`                |
| PublishedAt | time.Time     | Fecha de publicación                 |
| CreatedAt   | time.Time     | Fecha de creación                    |
| UpdatedAt   | time.Time     | Última modificación                  |

### User

| Campo        | Tipo      | Descripción                              |
|--------------|-----------|------------------------------------------|
| ID           | ObjectID  | Identificador único                      |
| Name         | string    | Nombre visible                           |
| Email        | string    | Email (único)                            |
| PasswordHash | string    | Hash bcrypt (nunca se serializa a JSON)  |
| Bio          | string    | Biografía del autor                      |
| Avatar       | string    | URL de la imagen de perfil               |
| CreatedAt    | time.Time | Fecha de creación                        |
| UpdatedAt    | time.Time | Última modificación                      |

### Comment

| Campo     | Tipo      | Descripción                     |
|-----------|-----------|---------------------------------|
| ID        | ObjectID  | Identificador único             |
| PostID    | ObjectID  | Referencia al post comentado    |
| AuthorID  | ObjectID  | Referencia al usuario autor     |
| Content   | string    | Texto del comentario            |
| CreatedAt | time.Time | Fecha de creación               |

### Category

| Campo       | Tipo     | Descripción            |
|-------------|----------|------------------------|
| ID          | ObjectID | Identificador único    |
| Name        | string   | Nombre de la categoría |
| Slug        | string   | URL amigable           |
| Description | string   | Descripción opcional   |

### Tag

| Campo | Tipo     | Descripción         |
|-------|----------|---------------------|
| ID    | ObjectID | Identificador único |
| Name  | string   | Nombre del tag      |
| Slug  | string   | URL amigable        |

## Responsabilidades por capa

### `cmd/app/` — Capa de presentación y cableado

- **main.go**: Punto de entrada. Inicializa la DB, crea los repositorios concretos (MongoDB), los inyecta en los handlers y arranca el servidor. Es el **único archivo que conoce la implementación concreta** de los repositorios.
- **handlers/*.go**: Structs que reciben repositorios como dependencia. Usan `*gin.Context` para decodificar requests (`c.ShouldBindJSON`, `c.Param`) y serializar respuestas (`c.JSON`). La lógica de negocio (ej: hashing de passwords) vive aquí, no en el repositorio.
- **routes/routes.go**: Crea un `gin.Engine`, aplica middleware global, define grupos de rutas (públicas y protegidas) y registra los handlers.

### `internal/middleware/` — Concerns transversales

Cada middleware es una función `gin.HandlerFunc` que usa `c.Next()` para pasar al siguiente handler:

1. **Values**: Genera un TraceID aleatorio y lo guarda en `*gin.Context` con `c.Set()`.
2. **RequestLogger**: Mide latencia entre antes y después de `c.Next()`, registra método, path, IP, status y duración.
3. **Auth**: Extrae el token Bearer del header `Authorization` y lo almacena como UserID. Usa `c.AbortWithStatusJSON()` si falla.
4. **gin.Recovery()**: Middleware built-in de Gin que recupera panics y responde 500.

### `internal/sys/` — Infraestructura

- **app/app.go**: Inicializa el logger de la aplicación con prefijo `[blog]`.
- **app/values.go**: Define el struct `Values` (TraceID, UserID) y la clave de contexto `KeyValues`.
- **db/mongo.go**: Gestiona la conexión a MongoDB. Lee `MONGO_URI` y `MONGO_DB` del entorno. Expone `Init()`, `Close()` y `Database()`.

### `internal/{post,user,comment,category,tag}/` — Dominios de negocio

Cada dominio sigue el mismo patrón de dos archivos:

- **model.go**: Define el struct del modelo con tags `bson` (MongoDB) y `json` (serialización HTTP).
- **repository.go**: Define la interfaz `Repository` con las operaciones permitidas. No importa paquetes de MongoDB ni HTTP.

### `internal/storage/mongo/` — Implementación de repositorios

Cada archivo implementa la interfaz `Repository` de un dominio usando el driver oficial de MongoDB. Reciben un `*mongo.Database` en su constructor.

## Flujo de una petición

```
HTTP Request
    │
    ▼
gin.Engine               →  Rutea por método + path
    │
    ▼
Values Middleware         →  Genera TraceID, lo guarda en gin.Context
    │
    ▼
RequestLogger Middleware  →  Mide latencia, registra request
    │
    ▼
gin.Recovery()           →  Captura panics
    │
    ▼
[Auth Middleware]         →  Solo en rutas protegidas: valida Bearer token
    │
    ▼
Handler (handlers/*.go)  →  c.ShouldBindJSON / c.Param → llama al repo
    │
    ▼
Repository (interfaz)    →  Contrato: qué operaciones existen
    │
    ▼
MongoRepo (storage/)     →  Implementación: ejecuta query contra MongoDB
    │
    ▼
c.JSON(status, data)     →  Serializa resultado y responde al cliente
```

## Endpoints

### Públicos (sin autenticación)

| Método | Ruta                           | Handler                | Descripción                  |
|--------|--------------------------------|------------------------|------------------------------|
| GET    | `/v1/posts`                    | PostHandler.List       | Listar posts publicados      |
| GET    | `/v1/posts/{slug}`             | PostHandler.GetBySlug  | Obtener post por slug        |
| GET    | `/v1/posts/{slug}/comments`    | CommentHandler.ListByPost | Comentarios de un post    |
| GET    | `/v1/categories`               | CategoryHandler.List   | Listar categorías            |
| GET    | `/v1/tags`                     | TagHandler.List        | Listar tags                  |

### Protegidos (requieren autenticación)

| Método | Ruta                           | Handler                | Descripción                  |
|--------|--------------------------------|------------------------|------------------------------|
| POST   | `/v1/posts`                    | PostHandler.Create     | Crear post (borrador)        |
| POST   | `/v1/posts/{slug}/comments`    | CommentHandler.Create  | Crear comentario en un post  |
| POST   | `/v1/categories`               | CategoryHandler.Create | Crear categoría              |
| POST   | `/v1/tags`                     | TagHandler.Create      | Crear tag                    |
| POST   | `/v1/users`                    | UserHandler.Create     | Registrar usuario            |
| GET    | `/v1/users`                    | UserHandler.List       | Listar usuarios              |

## Tecnologías

| Tecnología | Uso |
|---|---|
| Go 1.25.7 | Lenguaje principal |
| `github.com/gin-gonic/gin` | Framework HTTP (routing, middleware, binding, JSON) |
| `go.mongodb.org/mongo-driver/v2` | Driver oficial de MongoDB |
| `golang.org/x/crypto/bcrypt` | Hashing seguro de contraseñas |
| MongoDB | Base de datos documental |

## Patrones de diseño utilizados

### Repository

Cada dominio define una interfaz `Repository` en su paquete. La implementación concreta (MongoDB) vive en `internal/storage/mongo/`. Los handlers dependen de la interfaz, no de la implementación. El cableado ocurre en `main.go`.

### Dependency Injection via structs

Los handlers son structs que reciben sus dependencias (repositorios) al ser construidos:

```go
type PostHandler struct {
    Repo post.Repository  // interfaz, no implementación concreta
}

func (h *PostHandler) List(w http.ResponseWriter, r *http.Request) {
    posts, err := h.Repo.List(r.Context())
    // ...
}
```

### Context-based value passing

El middleware inyecta valores en `context.Context` que los handlers extraen:

```go
// Middleware inyecta TraceID:
v := app.Values{TraceID: fmt.Sprintf("%x", b)}
ctx := context.WithValue(r.Context(), app.KeyValues, &v)

// Auth middleware agrega UserID:
v.UserID = token
```

### Gin middleware pattern

Cada middleware retorna un `gin.HandlerFunc` y usa `c.Next()` para continuar la cadena:

```go
func RequestLogger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next() // ejecuta el resto de la cadena
        app.Log.Printf("... %d %v", c.Writer.Status(), time.Since(start))
    }
}
```

### Grupos de rutas (Route Groups)

Gin permite agrupar rutas con middleware compartido, separando rutas públicas de protegidas:

```go
v1 := r.Group("/v1")

// Rutas públicas
v1.GET("/posts", h.Post.List)

// Rutas protegidas (Auth middleware solo aplica aquí)
auth := v1.Group("")
auth.Use(middleware.Auth())
auth.POST("/posts", h.Post.Create)
```

### Separación cmd / internal

- `cmd/` contiene el código que se compila a un binario ejecutable.
- `internal/` contiene código privado que no puede ser importado por otros módulos. Esto es una restricción enforced por el compilador de Go.

### Un paquete por dominio

Cada entidad del negocio vive en su propio paquete con `model.go` (estructura de datos) y `repository.go` (contrato de operaciones).

### API versionada

Los endpoints usan prefijo `/v1/` para permitir evolución del API sin romper clientes existentes.

## Variables de entorno

| Variable   | Requerida | Default  | Descripción                  |
|------------|-----------|----------|------------------------------|
| `MONGO_URI`| Sí        | —        | URI de conexión a MongoDB    |
| `MONGO_DB` | No        | `blog`   | Nombre de la base de datos   |
| `HOST`     | No        | `:3000`  | Dirección y puerto del servidor |

## Cómo ejecutar

```bash
export MONGO_URI="mongodb://localhost:27017"
export MONGO_DB="blog"
go run ./cmd/app
```

## Cómo agregar una nueva implementación (ej: PostgreSQL)

1. Crear `internal/storage/postgres/` con archivos que implementen las mismas interfaces.
2. En `main.go`, cambiar `storage.NewPostRepo(database)` por `postgres.NewPostRepo(db)`.
3. Los handlers, middleware y modelos **no cambian nada**.
