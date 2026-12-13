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
// jpackage org.allbinary.graphics.paint

// jclass StringLocationPaintable extends LocationPaintable
// jfield StringLocationPaintable value
var StringLocationPaintable__sinit int64 = 0
func StringLocationPaintable__clinit() int64 {
    if (StringLocationPaintable__sinit != 0) {
        return 0
    }
    StringLocationPaintable__sinit = 1
    LocationPaintable__clinit()
    return 0
    return 0
}
func StringLocationPaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func StringLocationPaintable__init_1(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    LocationPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    StringLocationPaintable__initFields(this)
        StringLocationPaintable__uset_value(this, l_value)
    return 0
    return 0
}
func StringLocationPaintable__new_1(p_value int64) int64 {
    StringLocationPaintable__clinit()
    var this int64 = jnew(jcid_StringLocationPaintable, jsize_StringLocationPaintable)
    _ = this
    StringLocationPaintable__init_1(this, p_value)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StringLocationPaintable__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_drawString_4__hSIII(l_graphics, StringLocationPaintable__uget_value(this), l_x, l_y, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

