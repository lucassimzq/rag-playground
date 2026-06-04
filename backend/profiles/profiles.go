package profiles

import (
	"context"
	"errors"

	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
)

type Profile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Industry string `json:"industry"`
	YearsExp int    `json:"yearsExp"`
	Bio      string `json:"bio"`
}

type ListResponse struct {
	Profiles []*Profile `json:"profiles"`
}

//encore:api public method=GET path=/profiles
func List(ctx context.Context) (*ListResponse, error) {
	rows, err := db.Query(ctx, `
		SELECT id, name, role, industry, years_exp, bio
		FROM profiles
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []*Profile
	for rows.Next() {
		p := &Profile{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Role, &p.Industry, &p.YearsExp, &p.Bio); err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return &ListResponse{Profiles: profiles}, rows.Err()
}

type GetParams struct {
	ID string `json:"id"`
}

//encore:api public method=GET path=/profiles/:id
func Get(ctx context.Context, id string) (*Profile, error) {
	p := &Profile{}
	err := db.QueryRow(ctx, `
		SELECT id, name, role, industry, years_exp, bio
		FROM profiles WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.Role, &p.Industry, &p.YearsExp, &p.Bio)
	if errors.Is(err, sqldb.ErrNoRows) {
		return nil, &errs.Error{Code: errs.NotFound, Message: "profile not found"}
	}
	return p, err
}
