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

// jclass LocationPaintable extends Object implements LocationPaintableInterface
var LocationPaintable__sinit int64 = 0
var LocationPaintable__sv_instance int64 = 0
func LocationPaintable__sget_instance() int64 {
    LocationPaintable__clinit()
    return LocationPaintable__sv_instance
    return 0
}
func LocationPaintable__sset_instance(v int64) int64 {
    LocationPaintable__clinit()
    LocationPaintable__sv_instance = v
    return v
    return 0
}
func LocationPaintable__clinit() int64 {
    if (LocationPaintable__sinit != 0) {
        return 0
    }
    LocationPaintable__sinit = 1
    Object__clinit()
    LocationPaintable__sv_instance = LocationPaintable__new_0()
    return 0
    return 0
}
func LocationPaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func LocationPaintable__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LocationPaintable__initFields(this)
    return 0
}
func LocationPaintable__new_0() int64 {
    LocationPaintable__clinit()
    var this int64 = jnew(jcid_LocationPaintable, jsize_LocationPaintable)
    _ = this
    LocationPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LocationPaintable__s_getInstance_0() int64 {
    LocationPaintable__clinit()
        return LocationPaintable__sget_instance()
    return 0
    return 0
}
func LocationPaintable__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    return 0
    return 0
}

