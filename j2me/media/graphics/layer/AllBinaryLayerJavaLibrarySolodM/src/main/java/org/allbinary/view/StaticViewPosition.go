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
// jpackage org.allbinary.view

// jclass StaticViewPosition extends ViewPosition
var StaticViewPosition__sinit int64 = 0
func StaticViewPosition__clinit() int64 {
    if (StaticViewPosition__sinit != 0) {
        return 0
    }
    StaticViewPosition__sinit = 1
    ViewPosition__clinit()
    return 0
    return 0
}
func StaticViewPosition__initFields(this int64) int64 {
    return 0
    return 0
}
func StaticViewPosition__init_3(this int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        ViewPosition__init_3(this, l_x, l_y, l_z)
        if (jexc != 0) {
    return 0
    }
        StaticViewPosition__initFields(this)
    return 0
    return 0
}
func StaticViewPosition__new_3(p_x int64, p_y int64, p_z int64) int64 {
    StaticViewPosition__clinit()
    var this int64 = jnew(jcid_StaticViewPosition, jsize_StaticViewPosition)
    _ = this
    StaticViewPosition__init_3(this, p_x, p_y, p_z)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StaticViewPosition__m_getX_0(this int64) int64 {
        return jm_getRawX_0(this)
    return 0
    return 0
}
func StaticViewPosition__m_getY_0(this int64) int64 {
        return jm_getRawY_0(this)
    return 0
    return 0
}
func StaticViewPosition__m_getZ_0(this int64) int64 {
        return jm_getRawZ_0(this)
    return 0
    return 0
}

