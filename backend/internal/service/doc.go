// Package service เก็บ use case ของแต่ละเส้น API เช่น เช็กสถานะระบบ สมัครสมาชิก ดูคำสั่งซื้อ
// เรียกใช้ storage ผ่าน interface (port) เพื่อให้เขียน unit test ด้วย fake repository ได้
//
// แต่ละไฟล์เรียงเหมือนกัน: interface ที่ไฟล์นี้ต้องใช้ → struct → constructor NewXxx → method
package service
