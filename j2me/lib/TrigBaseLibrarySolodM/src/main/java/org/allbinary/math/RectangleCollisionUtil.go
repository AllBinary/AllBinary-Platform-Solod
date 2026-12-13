//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.math

// jclass RectangleCollisionUtil extends Object
var RectangleCollisionUtil__sinit int64 = 0
var RectangleCollisionUtil__sv_instance int64 = 0
func RectangleCollisionUtil__sget_instance() int64 {
    RectangleCollisionUtil__clinit()
    return RectangleCollisionUtil__sv_instance
    return 0
}
func RectangleCollisionUtil__sset_instance(v int64) int64 {
    RectangleCollisionUtil__clinit()
    RectangleCollisionUtil__sv_instance = v
    return v
    return 0
}
func RectangleCollisionUtil__clinit() int64 {
    if (RectangleCollisionUtil__sinit != 0) {
        return 0
    }
    RectangleCollisionUtil__sinit = 1
    Object__clinit()
    RectangleCollisionUtil__sv_instance = RectangleCollisionUtil__new_0()
    return 0
    return 0
}
func RectangleCollisionUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func RectangleCollisionUtil__s_getInstance_0() int64 {
    RectangleCollisionUtil__clinit()
        return RectangleCollisionUtil__sget_instance()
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
func RectangleCollisionUtil__m_isCollision_8__pIIIIIIII(this int64, p_rectX1 int64, p_rectY1 int64, p_rectX2 int64, p_rectY2 int64, p_rect2X1 int64, p_rect2Y1 int64, p_rect2X2 int64, p_rect2Y2 int64) int64 {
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
        if jt(jb(jt(jb(jt(jb(jt(jb(l_rect2X1 >= l_rectX2)) || jt(jb(l_rect2Y1 >= l_rectY2)))) || jt(jb(l_rect2X2 <= l_rectX1)))) || jt(jb(l_rect2Y2 <= l_rectY1)))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}
func RectangleCollisionUtil__m_isInside_6__pIIIIII(this int64, p_rectX1 int64, p_rectY1 int64, p_rectX2 int64, p_rectY2 int64, p_x int64, p_y int64) int64 {
    var l_rectX1 int64 = p_rectX1
    _ = l_rectX1
    var l_rectY1 int64 = p_rectY1
    _ = l_rectY1
    var l_rectX2 int64 = p_rectX2
    _ = l_rectX2
    var l_rectY2 int64 = p_rectY2
    _ = l_rectY2
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        if jt(jb(jt(jb(jt(jb(jt(jb(l_x >= l_rectX2)) || jt(jb(l_y >= l_rectY2)))) || jt(jb(l_x <= l_rectX1)))) || jt(jb(l_y <= l_rectY1)))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}

