// Package handler แปลง HTTP request ของ Fiber เป็นการเรียก service แล้วตอบเป็น JSON
// (adapter ฝั่ง HTTP) ตามแบบใน Bruno collection
//
// แต่ละไฟล์เรียงเหมือนกัน: interface ที่ไฟล์นี้ต้องใช้ → struct → constructor NewXxx → method
package handler
