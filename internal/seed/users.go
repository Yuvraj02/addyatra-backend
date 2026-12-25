package seed

import (
	"context"
	"time"

	usermodel "github.com/addyatra/backend/internal/modules/users/model"
)

type demoPerson struct {
	Key   string
	Name  string
	Email string
	Phone string
	Role  usermodel.Role
}

func demoPeople() []demoPerson {
	people := []demoPerson{
		{Key: "owner-1", Name: "Abhay Gangwal", Email: "owner@demo.addyatra.in", Phone: "+919800000001", Role: usermodel.RoleOwner},
	}
	for _, d := range demoDrivers() {
		people = append(people, demoPerson{
			Key: d.UserKey, Name: d.Name, Email: d.Email, Phone: d.Phone, Role: usermodel.RoleDriver,
		})
	}
	customers := []struct{ Key, Name, Email, Phone string }{
		{"cust-01", "Neha Gupta", "neha.gupta@demo.addyatra.in", "+919811000001"},
		{"cust-02", "Rohan Mehta", "rohan.mehta@demo.addyatra.in", "+919811000002"},
		{"cust-03", "Priya Nair", "priya.nair@demo.addyatra.in", "+919811000003"},
		{"cust-04", "Vikram Singh", "vikram.singh@demo.addyatra.in", "+919811000004"},
		{"cust-05", "Ananya Joshi", "ananya.joshi@demo.addyatra.in", "+919811000005"},
		{"cust-06", "Karan Patel", "karan.patel@demo.addyatra.in", "+919811000006"},
		{"cust-07", "Sneha Iyer", "sneha.iyer@demo.addyatra.in", "+919811000007"},
		{"cust-08", "Amit Saxena", "amit.saxena@demo.addyatra.in", "+919811000008"},
		{"cust-09", "Divya Rao", "divya.rao@demo.addyatra.in", "+919811000009"},
		{"cust-10", "Manish Tiwari", "manish.tiwari@demo.addyatra.in", "+919811000010"},
	}
	for _, c := range customers {
		people = append(people, demoPerson{
			Key: c.Key, Name: c.Name, Email: c.Email, Phone: c.Phone, Role: usermodel.RoleCustomer,
		})
	}
	return people
}

func (s *seeder) seedUsers(ctx context.Context) error {
	now := time.Now().UTC()
	for _, p := range demoPeople() {
		id := demoID("user:" + p.Key)
		user := &usermodel.User{
			ID: id, Email: p.Email, FullName: p.Name, Phone: p.Phone,
			Role: p.Role, Status: "active", IsDemo: true, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.saveDemo(ctx, "users.users", id, func() error {
			return s.db.WithContext(ctx).Create(user).Error
		}, func() error {
			return s.db.WithContext(ctx).Model(user).Where("id = ? AND is_demo = ?", id, true).
				Select("email", "full_name", "phone", "role", "status", "is_demo", "updated_at").
				Updates(user).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
