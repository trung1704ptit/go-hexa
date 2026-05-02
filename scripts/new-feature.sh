#!/usr/bin/env bash
# Scaffold a vertical slice; invoked via: make feature name=<snake_name>
# Creates domain, ports, application, postgres repo, dto, handler (+tests), routes; patches routes.go & main.go.
# Names: ^[a-z][a-z0-9_]*$
# routes.go: append after last *handler.*Handler field and last Register(v1, h.*).
# main.go: append after last "xH := handler.New...Handler(...)" and last "Name: xH," in HTTPHandlers{...}.

set -euo pipefail

die() { echo "error: $*" >&2; exit 1; }

NAME="${NAME:?Usage: make feature name=payment}"

if ! [[ "$NAME" =~ ^[a-z][a-z0-9_]*$ ]]; then
  die "invalid feature name (expected snake_case: make feature name=payment)"
fi

: "${ROOT:?ROOT is required}"
cd "$ROOT"

snake_to_pascal() {
  local s="$1" out="" part
  IFS=_ read -ra parts <<< "$s"
  for part in "${parts[@]}"; do
    [[ -z "$part" ]] && continue
    out+="$(tr '[:lower:]' '[:upper:]' <<< "${part:0:1}")${part:1}"
  done
  echo "$out"
}

# order_item -> orderItem (for orderItemRepo, etc.)
snake_to_camel() {
  local s="$1" parts out i
  IFS=_ read -ra parts <<< "$s"
  out="${parts[0]}"
  for ((i = 1; i < ${#parts[@]}; i++)); do
    local p="${parts[$i]}"
    [[ -z "$p" ]] && continue
    out+=$(tr '[:lower:]' '[:upper:]' <<< "${p:0:1}")${p:1}
  done
  echo "$out"
}

# Insert $3 after line number $2 (1-based) in file $1.
insert_after_line_num() {
  local file="$1" n="$2" block="$3"
  local i=0
  while IFS= read -r line || [[ -n "$line" ]]; do
    i=$((i + 1))
    printf '%s\n' "$line"
    if [[ "$i" -eq "$n" ]]; then
      printf '%s' "$block"
    fi
  done <"$file" >"${file}.tmp"
  mv "${file}.tmp" "$file"
}

# Add application/<pkg> import before "go-hexa/pkg/logger" if missing.
add_app_import_if_missing() {
  local file="$1" pkg="$2"
  grep -qF "go-hexa/internal/application/${pkg}" "$file" && return 0
  local line added=0
  while IFS= read -r line || [[ -n "$line" ]]; do
    if [[ "$added" -eq 0 && "$line" == *'"go-hexa/pkg/logger"'* ]]; then
      printf '\t"go-hexa/internal/application/%s"\n' "$pkg"
      added=1
    fi
    printf '%s\n' "$line"
  done <"$file" >"${file}.tmp"
  mv "${file}.tmp" "$file"
}

# Patch internal/adapters/http/routes/routes.go and cmd/api/main.go.
patch_routes_and_main() {
  local name="$1" pascal="$2" register_fn="$3"
  local camel field_line reg_line wire_lines handler_line
  local last_field_line last_reg_line last_wire_line last_handler_field_line
  camel="$(snake_to_camel "$name")"

  field_line=$'\t'"${pascal} *handler.${pascal}Handler"$'\n'
  reg_line=$'\t'"${register_fn}(v1, h.${pascal})"$'\n'
  wire_lines=$'\t'"${camel}Repo := postgres.New${pascal}Repository(pool)"$'\n'
  wire_lines+=$'\t'"${camel}Usecase := ${name}.New${pascal}Usecase(${camel}Repo)"$'\n'
  wire_lines+=$'\t'"${camel}H := handler.New${pascal}Handler(${camel}Usecase)"$'\n'
  handler_line=$'\t\t'"${pascal}: ${camel}H,"$'\n'

  local routes_go="$ROOT/internal/adapters/http/routes/routes.go"
  local main_go="$ROOT/cmd/api/main.go"

  if ! grep -qF "${pascal} *handler.${pascal}Handler" "$routes_go"; then
    last_field_line=$(grep -nE '^[[:space:]]*[A-Za-z][a-zA-Z0-9]*[[:space:]]+\*handler\.[A-Za-z]+Handler[[:space:]]*$' "$routes_go" | tail -1 | cut -d: -f1) || true
    [[ -n "$last_field_line" ]] || die "routes.go: no lines like \"\tName *handler.NameHandler\" found (HTTPHandlers struct)"
    insert_after_line_num "$routes_go" "$last_field_line" "$field_line"

    last_reg_line=$(grep -nE '^[[:space:]]*Register[A-Za-z]+\(v1, h\.[A-Za-z]+\)[[:space:]]*$' "$routes_go" | tail -1 | cut -d: -f1) || true
    [[ -n "$last_reg_line" ]] || die "routes.go: no lines like \"\tRegisterX(v1, h.Y)\" found"
    insert_after_line_num "$routes_go" "$last_reg_line" "$reg_line"
    echo "Updated routes.go"
  else
    echo "routes.go already has ${pascal}; skipped"
  fi

  add_app_import_if_missing "$main_go" "$name"

  if ! grep -qF "${camel}Repo :=" "$main_go"; then
    # Insert HTTPHandlers field first, then repo/usecase/handler wiring (later lines first so line numbers stay valid).
    last_handler_field_line=$(grep -nE '^[[:space:]]+[A-Za-z][a-zA-Z0-9]*:[[:space:]]+[^,]+H,[[:space:]]*$' "$main_go" | tail -1 | cut -d: -f1) || true
    [[ -n "$last_handler_field_line" ]] || die "main.go: no lines like \"\tOrder: orderH,\" in routes.HTTPHandlers{...}"
    insert_after_line_num "$main_go" "$last_handler_field_line" "$handler_line"

    last_wire_line=$(grep -nE '^[[:space:]]*[a-z][a-zA-Z0-9]*H := handler\.New[A-Za-z]+Handler\(' "$main_go" | tail -1 | cut -d: -f1) || true
    [[ -n "$last_wire_line" ]] || die "main.go: no lines like \"\torderH := handler.NewOrderHandler(...)\" found"
    insert_after_line_num "$main_go" "$last_wire_line" "$wire_lines"
    echo "Updated cmd/api/main.go"
  else
    echo "main.go already wires ${camel}; skipped"
  fi
}

PASCAL="$(snake_to_pascal "$NAME")"
REGISTER_FN="Register${PASCAL}s"
API_PATH="${NAME}s"

# Use *_domain.go so names like "smoke_test" do not produce smoke_test.go (Go treats *_test.go as tests-only).
domain_f="internal/domain/${NAME}_domain.go"
domain_test_f="internal/domain/${NAME}_domain_test.go"
ports_f="internal/ports/${NAME}_repository.go"
app_dir="internal/application/${NAME}"
app_f="${app_dir}/${NAME}_usecase.go"
app_test_f="${app_dir}/${NAME}_usecase_test.go"
pg_f="internal/adapters/db/postgres/${NAME}_repository.go"
# *_handler.go / *_routes.go so names like "smoke_test" are not *_test.go (Go excludes those from normal build).
handler_f="internal/adapters/http/handler/${NAME}_handler.go"
handler_test_f="internal/adapters/http/handler/${NAME}_handler_test.go"
routes_f="internal/adapters/http/routes/${NAME}_routes.go"
dto_f="internal/adapters/http/dto/${NAME}.go"
dto_test_f="internal/adapters/http/dto/${NAME}_test.go"

for f in "$domain_f" "$ports_f" "$app_f" "$pg_f" "$dto_f" "$handler_f" "$routes_f"; do
  [[ ! -f "$f" ]] || die "refusing to overwrite existing file: $f"
done
[[ ! -f "$domain_test_f" ]] || die "refusing to overwrite: $domain_test_f"
[[ ! -f "$app_test_f" ]] || die "refusing to overwrite: $app_test_f"
[[ ! -f "$dto_test_f" ]] || die "refusing to overwrite: $dto_test_f"
[[ ! -f "$handler_test_f" ]] || die "refusing to overwrite: $handler_test_f"

mkdir -p "$app_dir" internal/domain internal/ports internal/adapters/db/postgres \
  internal/adapters/http/dto internal/adapters/http/handler internal/adapters/http/routes

write_template() {
  local dest="$1"
  shift
  cat "$@" >"$dest"
}

write_template "$domain_f" <<EOF
package domain

import (
	"github.com/google/uuid"
)

// ${PASCAL} is a domain entity — extend fields and invariants as needed.
type ${PASCAL} struct {
	ID uuid.UUID
}
EOF

write_template "$domain_test_f" <<EOF
package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func Test${PASCAL}_ZeroID(t *testing.T) {
	var x ${PASCAL}
	require.Equal(t, uuid.Nil, x.ID)
}
EOF

write_template "$ports_f" <<EOF
package ports

import (
	"context"

	"go-hexa/internal/domain"

	"github.com/google/uuid"
)

// ${PASCAL}Repository is the persistence port for ${PASCAL}.
type ${PASCAL}Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.${PASCAL}, error)
}
EOF

write_template "$app_f" <<EOF
package ${NAME}

import (
	"context"

	"go-hexa/internal/domain"
	"go-hexa/internal/ports"

	"github.com/google/uuid"
)

// ${PASCAL}Usecase contains use cases for ${PASCAL}.
type ${PASCAL}Usecase struct {
	repo ports.${PASCAL}Repository
}

// New${PASCAL}Usecase wires dependencies through ports.
func New${PASCAL}Usecase(repo ports.${PASCAL}Repository) *${PASCAL}Usecase {
	return &${PASCAL}Usecase{repo: repo}
}

// Get returns a ${PASCAL} by ID.
func (u *${PASCAL}Usecase) Get(ctx context.Context, id uuid.UUID) (*domain.${PASCAL}, error) {
	return u.repo.GetByID(ctx, id)
}
EOF

write_template "$app_test_f" <<EOF
package ${NAME}

import (
	"context"
	"testing"

	"go-hexa/internal/domain"
	"go-hexa/internal/ports"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type fake${PASCAL}Repo struct {
	items map[uuid.UUID]domain.${PASCAL}
	err   error
}

func (f *fake${PASCAL}Repo) GetByID(ctx context.Context, id uuid.UUID) (*domain.${PASCAL}, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.items == nil {
		return nil, ports.ErrNotFound
	}
	x, ok := f.items[id]
	if !ok {
		return nil, ports.ErrNotFound
	}
	return &x, nil
}

func Test${PASCAL}Usecase_Get_NotFound(t *testing.T) {
	id := uuid.New()
	uc := New${PASCAL}Usecase(&fake${PASCAL}Repo{items: map[uuid.UUID]domain.${PASCAL}{}})

	_, err := uc.Get(context.Background(), id)
	require.Error(t, err)
	require.ErrorIs(t, err, ports.ErrNotFound)
}
EOF

write_template "$pg_f" <<EOF
package postgres

import (
	"context"
	"fmt"

	"go-hexa/internal/domain"
	"go-hexa/internal/ports"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ${PASCAL}Repository implements ports.${PASCAL}Repository. Replace GetByID when migrations exist.
type ${PASCAL}Repository struct {
	pool *pgxpool.Pool
}

// New${PASCAL}Repository constructs a ${PASCAL}Repository.
func New${PASCAL}Repository(pool *pgxpool.Pool) *${PASCAL}Repository {
	return &${PASCAL}Repository{pool: pool}
}

var _ ports.${PASCAL}Repository = (*${PASCAL}Repository)(nil)

// GetByID is a stub until persistence is implemented.
func (r *${PASCAL}Repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.${PASCAL}, error) {
	_ = r.pool
	return nil, fmt.Errorf("get ${NAME}: %w", ports.ErrNotFound)
}
EOF

write_template "$dto_f" <<EOF
package dto

import (
	"go-hexa/internal/domain"

	"github.com/google/uuid"
)

// ${PASCAL}Response is the HTTP representation of ${PASCAL} (API contract).
type ${PASCAL}Response struct {
	ID string \`json:"id"\`
}

// ${PASCAL}FromDomain maps domain entity to API DTO.
func ${PASCAL}FromDomain(x *domain.${PASCAL}) ${PASCAL}Response {
	if x == nil {
		return ${PASCAL}Response{}
	}
	return ${PASCAL}Response{
		ID: x.ID.String(),
	}
}

// Parse${PASCAL}ID parses a path/query id into uuid.UUID.
func Parse${PASCAL}ID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
EOF

write_template "$dto_test_f" <<EOF
package dto

import (
	"testing"

	"go-hexa/internal/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func Test${PASCAL}FromDomain(t *testing.T) {
	id := uuid.New()
	x := &domain.${PASCAL}{ID: id}
	got := ${PASCAL}FromDomain(x)
	require.Equal(t, id.String(), got.ID)
}

func Test${PASCAL}FromDomain_Nil(t *testing.T) {
	got := ${PASCAL}FromDomain(nil)
	require.Empty(t, got.ID)
}
EOF

write_template "$handler_f" <<EOF
package handler

import (
	"net/http"

	"go-hexa/internal/adapters/http/dto"
	"go-hexa/internal/application/${NAME}"

	"github.com/gin-gonic/gin"
)

// ${PASCAL}Handler serves HTTP for ${PASCAL}.
type ${PASCAL}Handler struct {
	usecase *${NAME}.${PASCAL}Usecase
}

// New${PASCAL}Handler constructs a ${PASCAL}Handler.
func New${PASCAL}Handler(usecase *${NAME}.${PASCAL}Usecase) *${PASCAL}Handler {
	return &${PASCAL}Handler{usecase: usecase}
}

// GetByID handles GET /${API_PATH}/:id.
func (h *${PASCAL}Handler) GetByID(c *gin.Context) {
	id, err := dto.Parse${PASCAL}ID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ent, err := h.usecase.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, dto.${PASCAL}FromDomain(ent))
}
EOF

write_template "$handler_test_f" <<EOF
package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-hexa/internal/application/${NAME}"
	"go-hexa/internal/domain"
	"go-hexa/internal/ports"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type stub${PASCAL}Repo struct{}

func (stub${PASCAL}Repo) GetByID(ctx context.Context, id uuid.UUID) (*domain.${PASCAL}, error) {
	return &domain.${PASCAL}{ID: id}, nil
}

func Test${PASCAL}Handler_GetByID_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	id := uuid.New()
	h := New${PASCAL}Handler(${NAME}.New${PASCAL}Usecase(stub${PASCAL}Repo{}))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: id.String()}}
	c.Request = httptest.NewRequest(http.MethodGet, "/${API_PATH}/"+id.String(), nil)

	h.GetByID(c)
	require.Equal(t, http.StatusOK, w.Code)
}

func Test${PASCAL}Handler_GetByID_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := New${PASCAL}Handler(${NAME}.New${PASCAL}Usecase(err${PASCAL}Repo{}))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: uuid.New().String()}}
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	h.GetByID(c)
	require.Equal(t, http.StatusNotFound, w.Code)
}

type err${PASCAL}Repo struct{}

func (err${PASCAL}Repo) GetByID(ctx context.Context, id uuid.UUID) (*domain.${PASCAL}, error) {
	return nil, ports.ErrNotFound
}
EOF

write_template "$routes_f" <<EOF
package routes

import (
	"go-hexa/internal/adapters/http/handler"

	"github.com/gin-gonic/gin"
)

// ${REGISTER_FN} registers ${PASCAL} routes under /api/v1 (path /${API_PATH}).
func ${REGISTER_FN}(v1 *gin.RouterGroup, h *handler.${PASCAL}Handler) {
	g := v1.Group("/${API_PATH}")
	{
		g.GET("/:id", h.GetByID)
	}
}
EOF

gofmt -w "$domain_f" "$domain_test_f" "$ports_f" "$app_f" "$app_test_f" "$pg_f" \
  "$dto_f" "$handler_f" "$handler_test_f" "$routes_f"

patch_routes_and_main "$NAME" "$PASCAL" "$REGISTER_FN"
gofmt -w "$ROOT/internal/adapters/http/routes/routes.go" "$ROOT/cmd/api/main.go"

echo ""
echo "Created feature \"$NAME\" (${PASCAL}). Run: go build ./..."

