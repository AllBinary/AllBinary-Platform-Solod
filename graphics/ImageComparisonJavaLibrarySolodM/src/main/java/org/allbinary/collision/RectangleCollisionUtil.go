//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.collision
// jclass RectangleCollisionUtil extends Object
var RectangleCollisionUtil__sinit int64 = 0
func RectangleCollisionUtil__clinit() int64 {
	if (RectangleCollisionUtil__sinit != 0) {
		return 0
	}
	RectangleCollisionUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func RectangleCollisionUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func RectangleCollisionUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RectangleCollisionUtil__initFields(this)
	return 0
	return 0
}
func RectangleCollisionUtil__new_0() int64 {
	RectangleCollisionUtil__clinit()
	var this int64 = jnew(jcid_RectangleCollisionUtil, jsize_RectangleCollisionUtil)
	_ = this
	RectangleCollisionUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RectangleCollisionUtil__s_isCollision_2__pOO(p_rectangle int64, p_point int64) int64 {
	RectangleCollisionUtil__clinit()
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	var l_point int64 = p_point
	_ = l_point
	if jt(jb((jt(jb((jt(jb((jt(jb((jm_getX_0(l_point) > (ji((jgetf_x(l_rectangle) + jm_getWidth_0(l_rectangle))))))) || jt(jb((jm_getY_0(l_point) > (ji((jgetf_y(l_rectangle) + jm_getHeight_0(l_rectangle)))))))))) || jt(jb((jm_getX_0(l_point) < jgetf_x(l_rectangle))))))) || jt(jb((jm_getY_0(l_point) < jgetf_y(l_rectangle))))))) {
		return 0
	} else {
		return 1
	}
	return 0
	return 0
}
func RectangleCollisionUtil__s_isCollision_2__pOO(p_rectangle1 int64, p_rectangle2 int64) int64 {
	RectangleCollisionUtil__clinit()
	var l_rectangle1 int64 = p_rectangle1
	_ = l_rectangle1
	var l_rectangle2 int64 = p_rectangle2
	_ = l_rectangle2
	return RectangleCollisionUtil__s_isCollision_8__hIIIIIIII(jgetf_x(l_rectangle1), jgetf_y(l_rectangle1), ji((jgetf_x(l_rectangle1) + jgetf_width(l_rectangle1))), ji((jgetf_y(l_rectangle1) + jgetf_height(l_rectangle1))), jgetf_x(l_rectangle2), jgetf_y(l_rectangle2), ji((jgetf_x(l_rectangle2) + jgetf_width(l_rectangle2))), ji((jgetf_y(l_rectangle2) + jgetf_height(l_rectangle2))))
	return 0
	return 0
}
func RectangleCollisionUtil__s_isCollision_8__pIIIIIIII(p_rectX1 int64, p_rectY1 int64, p_rectX2 int64, p_rectY2 int64, p_rect2X1 int64, p_rect2Y1 int64, p_rect2X2 int64, p_rect2Y2 int64) int64 {
	RectangleCollisionUtil__clinit()
	var l_rectX1 int64 = p_rectX1
	_ = l_rectX1
	var l_rectY1 int64 = p_rectY1
	_ = l_rectY1
	var l_rectX2 int64 = p_rectX2
	_ = l_rectX2
	var l_rectY2 int64 = p_rectY2
	_ = l_rectY2
	var l_rect2X1 int64 = p_rect2X1
	_ = l_rect2X1
	var l_rect2Y1 int64 = p_rect2Y1
	_ = l_rect2Y1
	var l_rect2X2 int64 = p_rect2X2
	_ = l_rect2X2
	var l_rect2Y2 int64 = p_rect2Y2
	_ = l_rect2Y2
	if jt(jb((jt(jb((jt(jb((jt(jb((l_rect2X1 >= l_rectX2))) || jt(jb((l_rect2Y1 >= l_rectY2)))))) || jt(jb((l_rect2X2 <= l_rectX1)))))) || jt(jb((l_rect2Y2 <= l_rectY1)))))) {
		return 0
	} else {
		return 1
	}
	return 0
	return 0
}

