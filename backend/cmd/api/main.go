// คำสั่ง api คือ backend ของร้าน รันด้วย make dev-be
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/superdev-tech/sda-shop/backend/internal/filestore"
	"github.com/superdev-tech/sda-shop/backend/internal/handler"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/auth"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/config"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/database"
	"github.com/superdev-tech/sda-shop/backend/internal/router"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
	"github.com/superdev-tech/sda-shop/backend/internal/storage"
)

// shutdownTimeout เวลาที่ให้ request ที่ค้างทำให้เสร็จตอนปิด ต้องน้อยกว่าเวลาที่ระบบรอก่อนส่ง SIGKILL
const shutdownTimeout = 5 * time.Second

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "backend เริ่มไม่ได้:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// ประกอบตัวต่อเลโก้จากในออกนอก: kernel → storage → service → handler → router → Fiber app
	tokens := auth.NewTokenMaker(cfg.JWTSecret)

	storageLayer := storage.New(storage.Ports{DB: pool})

	fileLayer := filestore.New(filestore.Ports{
		HTTP:      &http.Client{Timeout: 15 * time.Second},
		BaseURL:   cfg.SupabaseURL,
		SecretKey: cfg.SupabaseSecretKey,
	})

	serviceLayer := service.New(service.Ports{
		StorageLayer: storageLayer,
		Tokens:       tokens,
		Files:        fileLayer,
	})

	handlerLayer := handler.New(handler.Ports{
		ServiceLayer: serviceLayer,
	})

	routerLayer := router.New(router.Ports{
		HandlerLayer: handlerLayer,
		Tokens:       tokens,
	})

	// สร้าง Fiber app เสียบ middleware ที่ใช้กับทุกเส้น แล้วให้ router ผูก route
	app := fiber.New(fiber.Config{
		AppName:               "sda-shop",
		DisableStartupMessage: true,
	})
	app.Use(logger.New())
	app.Use(router.CORS(cfg.FrontendOrigin))
	routerLayer.Mount(app)

	// graceful shutdown (คลิป 7.3): goroutine นี้รอสัญญาณ SIGINT (Ctrl+C) หรือ SIGTERM
	// (Vercel / docker stop) แล้วหยุดรับ request ใหม่ ให้ request ที่ค้างอยู่ทำจนเสร็จ
	// แต่รอไม่เกิน shutdownTimeout เพราะถ้าช้ากว่าที่ระบบรอ (docker stop 10 วินาที,
	// Vercel ราว 30 วินาที) จะโดน SIGKILL ซึ่งดักไม่ได้ request ที่ค้างจะขาดกลางทาง
	go func() {
		<-ctx.Done()
		fmt.Printf("ได้รับสัญญาณปิด กำลังปิด backend (รอ request ที่ค้างไม่เกิน %s)\n", shutdownTimeout)
		if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil {
			fmt.Fprintln(os.Stderr, "ปิดไม่ทันเวลา:", err)
		}
	}()

	// เปิด port ก่อน แล้วค่อยบอกว่าพร้อม จะได้ไม่ขึ้นว่าพร้อมทั้งที่ port ถูกใช้อยู่
	ln, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			return fmt.Errorf("port %s ถูกใช้อยู่แล้ว อาจเปิด make dev ค้างไว้อีกหน้าต่าง ให้ปิดหน้าต่างนั้นด้วย Ctrl+C หรือเปลี่ยน PORT ใน .env", cfg.Port)
		}
		return err
	}

	fmt.Printf("backend พร้อมแล้วที่ http://localhost:%s (ลองเปิด /healthz)\n", cfg.Port)
	return app.Listener(ln)
}
