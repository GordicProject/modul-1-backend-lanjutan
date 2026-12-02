package helper

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
)

// ErrInvalidCursor memberi tahu service bahwa cursor yang dikirim
// tidak dapat diurai; diterjemahkan menjadi 400 BAD_REQUEST.
var ErrInvalidCursor = fiber.NewError(fiber.StatusBadRequest, "cursor tidak valid")

// CursorQuery adalah bentuk data yang dibutuhkan repository untuk
// menjalankan keyset pagination.
type CursorQuery = model.CursorQuery

// EncodeCursor mengubah penanda menjadi satu string yang aman di URL.
//
// base64 dipakai agar bentuk internalnya dapat kita ubah tanpa mengubah
// kontrak API. Perlu ditegaskan: base64 adalah PENGKODEAN, bukan
// enkripsi. Siapa pun dapat membacanya, dan siapa pun dapat menyusun
// cursor palsu. Karena itu cursor tidak boleh memuat apa pun yang
// bersifat rahasia atau yang dipercaya sebagai dasar hak akses.
func EncodeCursor(createdAt time.Time, id int) string {
	raw := strconv.FormatInt(createdAt.UTC().UnixNano(), 10) +
		"|" + strconv.Itoa(id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor membaca kembali penanda dari string.
//
// Seluruh jalur kegagalan mengembalikan error, tidak ada yang "diperbaiki
// diam-diam". Cursor rusak berarti permintaan client memang salah, dan
// client berhak tahu itu lewat 400 — bukan diam-diam dikembalikan ke
// halaman pertama seolah tidak terjadi apa-apa.
func DecodeCursor(encoded string) (model.Cursor, error) {
	if strings.TrimSpace(encoded) == "" {
		return model.Cursor{}, ErrInvalidCursor
	}
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return model.Cursor{}, ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 2 {
		return model.Cursor{}, ErrInvalidCursor
	}
	nanos, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return model.Cursor{}, ErrInvalidCursor
	}
	id, err := strconv.Atoi(parts[1])
	if err != nil || id < 1 {
		return model.Cursor{}, ErrInvalidCursor
	}
	return model.Cursor{CreatedAt: time.Unix(0, nanos).UTC(), ID: id}, nil
}

// ParseCursorQuery membaca parameter query limit, cursor, search,
// dan is_active dari request.
//
// limit diberi batas maksimum untuk mencegah satu request membebani
// database berlebihan. Nilai default dan maksimum disesuaikan dengan
// kebutuhan proyek; untuk praktikum, maksimum 100 sudah cukup.
func ParseCursorQuery(c *fiber.Ctx) (model.CursorQuery, error) {
	const maxLimit = 100

	limit := 20
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return model.CursorQuery{},
				BadRequest("limit harus berupa angka positif")
		}
		if parsed > maxLimit {
			parsed = maxLimit
		}
		limit = parsed
	}

	var after *model.Cursor
	if raw := c.Query("cursor"); raw != "" {
		decoded, err := DecodeCursor(raw)
		if err != nil {
			return model.CursorQuery{}, err
		}
		after = &decoded
	}

	var isActive *bool
	if raw := c.Query("is_active"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return model.CursorQuery{},
				BadRequest("is_active harus berupa true atau false")
		}
		isActive = &parsed
	}

	return model.CursorQuery{
		Search:   c.Query("search"),
		IsActive: isActive,
		After:    after,
		Limit:    limit,
	}, nil
}
