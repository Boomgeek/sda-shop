// Package storage คุยกับ PostgreSQL ด้วย raw SQL ผ่าน pgx (adapter ฝั่งฐานข้อมูล)
//
// แต่ละไฟล์เรียงเหมือนกัน: struct → constructor NewXxx → method
// storage ไม่ต้องประกาศ interface เอง เพราะ service เป็นคนประกาศว่าต้องการอะไร
// storage แค่มี method ตรงตามนั้น Go ก็นับว่าใช้แทนกันได้
package storage
