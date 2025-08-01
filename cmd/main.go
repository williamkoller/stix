package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/williamkoller/stix/internal/domain/usr"
)

func main() {
	u := usr.User{
		Name:     "William Koller",
		Nickname: "",
		Age:      36,
		Email:    "william@mail.com",
		Pass:     "Q!W@E#R$T%Y¨&1937dopas",
	}
	us := usr.NewUser(&u)

	app := fiber.New()

	app.Get("/users", func(c *fiber.Ctx) error {
		return c.JSON(us)
	})

	app.Listen(":3000")

}
