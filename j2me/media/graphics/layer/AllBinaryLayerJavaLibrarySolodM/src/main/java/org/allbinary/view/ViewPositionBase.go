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

// jclass ViewPositionBase extends GPoint
var ViewPositionBase__sinit int64 = 0
var ViewPositionBase__sv_NULL_VIEW_POSITION int64 = 0
func ViewPositionBase__sget_NULL_VIEW_POSITION() int64 {
    ViewPositionBase__clinit()
    return ViewPositionBase__sv_NULL_VIEW_POSITION
    return 0
}
func ViewPositionBase__sset_NULL_VIEW_POSITION(v int64) int64 {
    ViewPositionBase__clinit()
    ViewPositionBase__sv_NULL_VIEW_POSITION = v
    return v
    return 0
}
func ViewPositionBase__clinit() int64 {
    if (ViewPositionBase__sinit != 0) {
        return 0
    }
    ViewPositionBase__sinit = 1
    GPoint__clinit()
    ViewPositionBase__sv_NULL_VIEW_POSITION = ViewPositionBase__new_3(0, 0, 0)
    return 0
    return 0
}
func ViewPositionBase__initFields(this int64) int64 {
    return 0
    return 0
}
func ViewPositionBase__init_3(this int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        GPoint__init_3(this, l_x, l_y, l_z)
        if (jexc != 0) {
    return 0
    }
        ViewPositionBase__initFields(this)
    return 0
    return 0
}
func ViewPositionBase__new_3(p_x int64, p_y int64, p_z int64) int64 {
    ViewPositionBase__clinit()
    var this int64 = jnew(jcid_ViewPositionBase, jsize_ViewPositionBase)
    _ = this
    ViewPositionBase__init_3(this, p_x, p_y, p_z)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ViewPositionBase__m_getX2_0(this int64) int64 {
        return jm_getX_0(this)
    return 0
    return 0
}
func ViewPositionBase__m_getY2_0(this int64) int64 {
        return jm_getY_0(this)
    return 0
    return 0
}
func ViewPositionBase__m_getZ2_0(this int64) int64 {
        return jm_getZ_0(this)
    return 0
    return 0
}
func ViewPositionBase__m_setAllbinaryLayer_1__pO(this int64, p_allbinaryLayer int64) int64 {
    var l_allbinaryLayer int64 = p_allbinaryLayer
    _ = l_allbinaryLayer
    return 0
    return 0
}

