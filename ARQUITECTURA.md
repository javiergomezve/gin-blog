# Arquitectura del Proyecto — Blog API REST en Go con MongoDB

## Resumen

API REST en Go para un blog con soporte de posts, comentarios, categorías, tags y usuarios. Usa la biblioteca estándar `net/http` (Go 1.22+ routing), el driver oficial de MongoDB (`mongo-driver/v2`) y `bcrypt` para hashing de contraseñas.

## Estructura de directorios

```
blog/
├── cmd/app/                        # Punto de entrada de la aplicación
│   ├── main.go                     # Arranque del servidor (:3000)
│   ├── handlers/                   # Handlers HTTP por recurso
│   │   ├── post.go                 # List, GetBySlug, Create
│   │   ├── user.go                 # List, Create
│   │   ├── comment.go              # ListByPost, Create
│   │   ├── category.go             # List, Create
│   │   └── tag.go                  # List, Create
│   └── routes/
│       └── routes.go               # Definición de rutas y cadena de middleware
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
│   │       └── mongo.go            # Conexión a MongoDB (Init, Close, Collection)
│   ├── post/                       # Dominio de posts
│   │   ├── model.go                # Modelo Post (title, slug, content, status, tags...)
│   │   └── post.go                 # List, GetBySlug, GetByID, Create, Publish, ListByAuthor
│   ├── user/                       # Dominio de usuarios
│   │   ├── model.go                # Modelo User (name, email, password_hash, bio, avatar)
│   │   └── user.go                 # List, GetByID, GetByEmail, Create (con bcrypt)
│   ├── comment/                    # Dominio de comentarios
│   │   ├── model.go                # Modelo Comment (post_id, author_id, content)
│   │   └── comment.go              # ListByPost, Create
│   ├── category/                   # Dominio de categorías
│   │   ├── model.go                # Modelo Category (name, slug, description)
│   │   └── category.go             # List, GetBySlug, Create
│   └── tag/                        # Dominio de tags
│       ├── model.go                # Modelo Tag (name, slug)
│       └── tag.go                  # List, GetBySlug, Create
├── go.mod                          # Definición del módulo Go
└── go.sum                          # Checksums de dependencias
```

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

### `cmd/app/` — Capa de presentación

- **main.go**: Lee variables de entorno (`HOST`, `MONGO_URI`, `MONGO_DB`), inicializa logger y base de datos, arranca el servidor HTTP.
- **handlers/*.go**: Reciben peticiones HTTP, decodifican el body JSON, delegan a la capa de negocio y serializan la respuesta. No contienen lógica de negocio.
- **routes/routes.go**: Define los endpoints, asocia cada ruta con su handler y compone la cadena de middleware.

### `internal/middleware/` — Concerns transversales

Cada middleware es una función `func(http.Handler) http.Handler` que envuelve al handler siguiente:

1. **Values**: Genera un TraceID aleatorio y lo inyecta en el contexto del request.
2. **RequestLogger**: Captura el status code con un `statusRecorder` y registra método, path, IP, status y latencia.
3. **Auth**: Extrae el token Bearer del header `Authorization` y lo almacena como UserID en el contexto.

### `internal/sys/` — Infraestructura

- **app/app.go**: Inicializa el logger de la aplicación con prefijo `[blog]`.
- **app/values.go**: Define el struct `Values` (TraceID, UserID) y la clave de contexto `KeyValues`.
- **db/mongo.go**: Gestiona la conexión a MongoDB. Lee `MONGO_URI` y `MONGO_DB` del entorno. Expone `Init()`, `Close()` y `Collection(name)`.

### `internal/{post,user,comment,category,tag}/` — Dominios de negocio

Cada dominio sigue el mismo patrón de dos archivos:

- **model.go**: Define el struct del modelo con tags `bson` (MongoDB) y `json` (serialización HTTP).
- **{dominio}.go**: Funciones de negocio que operan contra MongoDB. Reciben `context.Context` como primer parámetro. No importan paquetes HTTP.

## Flujo de una petición

```
HTTP Request
    │
    ▼
Values Middleware        →  Genera TraceID, lo inyecta en contexto
    │
    ▼
RequestLogger Middleware →  Registra método, path, IP, mide latencia
    │
    ▼
ServeMux (Go 1.22+)      →  Rutea por método + path al handler correcto
    │
    ▼
Handler (handlers/*.go)  →  Decodifica body, llama a lógica de negocio
    │
    ▼
Dominio (internal/*)     →  Ejecuta operación contra MongoDB
    │
    ▼
db.Collection()          →  Obtiene referencia a la colección
    │
    ▼
JSON Response            →  Serializa resultado y responde al cliente
```

## Endpoints

### Públicos (sin autenticación)

| Método | Ruta                           | Handler              | Descripción                  |
|--------|--------------------------------|----------------------|------------------------------|
| GET    | `/v1/posts`                    | PostList             | Listar posts publicados      |
| GET    | `/v1/posts/{slug}`             | PostGetBySlug        | Obtener post por slug        |
| GET    | `/v1/posts/{slug}/comments`    | CommentListByPost    | Comentarios de un post       |
| GET    | `/v1/categories`               | CategoryList         | Listar categorías            |
| GET    | `/v1/tags`                     | TagList              | Listar tags                  |

### Protegidos (requieren autenticación)

| Método | Ruta                           | Handler              | Descripción                  |
|--------|--------------------------------|----------------------|------------------------------|
| POST   | `/v1/posts`                    | PostCreate           | Crear post (borrador)        |
| POST   | `/v1/posts/{slug}/comments`    | CommentCreate        | Crear comentario en un post  |
| POST   | `/v1/categories`               | CategoryCreate       | Crear categoría              |
| POST   | `/v1/tags`                     | TagCreate            | Crear tag                    |
| POST   | `/v1/users`                    | UserCreate           | Registrar usuario            |
| GET    | `/v1/users`                    | UserList             | Listar usuarios              |

## Tecnologías

| Tecnología | Uso |
|---|---|
| Go 1.25.7 | Lenguaje principal |
| `net/http` (stdlib) | Servidor HTTP y routing (Go 1.22+ pattern matching) |
| `go.mongodb.org/mongo-driver/v2` | Driver oficial de MongoDB |
| `golang.org/x/crypto/bcrypt` | Hashing seguro de contraseñas |
| MongoDB | Base de datos documental |

## Patrones de diseño utilizados

### Context-based value passing

El middleware inyecta valores en `context.Context` que los handlers extraen:

```go
// Middleware inyecta TraceID:
v := app.Values{TraceID: fmt.Sprintf("%x", b)}
ctx := context.WithValue(r.Context(), app.KeyValues, &v)

// Auth middleware agrega UserID:
v.UserID = token
```

### Middleware como funciones wrapper (standard library pattern)

Cada middleware recibe un `http.Handler` y retorna un nuevo `http.Handler`:

```go
func RequestLogger(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(rec, r)
        app.Log.Printf("... %v", time.Since(start))
    })
}

// Composición en routes.go:
handler = middleware.RequestLogger(handler)
handler = middleware.Values(handler)
```

### Separación cmd / internal

- `cmd/` contiene el código que se compila a un binario ejecutable.
- `internal/` contiene código privado que no puede ser importado por otros módulos. Esto es una restricción enforced por el compilador de Go.

### Un paquete por dominio

Cada entidad del negocio (`post`, `user`, `comment`, `category`, `tag`) vive en su propio paquete con dos archivos: `model.go` para la estructura de datos y `{nombre}.go` para la lógica.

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
