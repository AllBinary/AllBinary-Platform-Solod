// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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

// jclass ViewPosition extends ViewPositionBase
// jfield ViewPosition allbinaryLayer
var ViewPosition__sinit int64 = 0
func ViewPosition__clinit() int64 {
    if (ViewPosition__sinit != 0) {
        return 0
    }
    ViewPosition__sinit = 1
    ViewPositionBase__clinit()
    return 0
    return 0
}
func ViewPosition__initFields(this int64) int64 {
    ViewPosition__uset_allbinaryLayer(this, AllBinaryLayer__sget_NULL_ALLBINARY_LAYER())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ViewPosition__s_getInstanceD_0() int64 {
    ViewPosition__clinit()
        return ViewPosition__new_3(0, 0, 0)
    return 0
    return 0
}
func ViewPosition__init_3(this int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        ViewPositionBase__init_3(this, l_x, l_y, l_z)
        if (jexc != 0) {
    return 0
    }
        ViewPosition__initFields(this)
    return 0
    return 0
}
func ViewPosition__new_3(p_x int64, p_y int64, p_z int64) int64 {
    ViewPosition__clinit()
    var this int64 = jnew(jcid_ViewPosition, jsize_ViewPosition)
    _ = this
    ViewPosition__init_3(this, p_x, p_y, p_z)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ViewPosition__m_getX_0(this int64) int64 {
        return jm_getXP_0(ViewPosition__uget_allbinaryLayer(this))
    return 0
    return 0
}
func ViewPosition__m_getY_0(this int64) int64 {
        return jm_getYP_0(ViewPosition__uget_allbinaryLayer(this))
    return 0
    return 0
}
func ViewPosition__m_getZ_0(this int64) int64 {
        return jm_getZP_0(ViewPosition__uget_allbinaryLayer(this))
    return 0
    return 0
}
func ViewPosition__m_getX2_0(this int64) int64 {
        return ji(jm_getX_0(this) + jm_getWidth_0(ViewPosition__uget_allbinaryLayer(this)))
    return 0
    return 0
}
func ViewPosition__m_getY2_0(this int64) int64 {
        return ji(jm_getY_0(this) + jm_getHeight_0(ViewPosition__uget_allbinaryLayer(this)))
    return 0
    return 0
}
func ViewPosition__m_getZ2_0(this int64) int64 {
        return ji((jladd(jm_getZ_0(this), jm_getDepth_0(ViewPosition__uget_allbinaryLayer(this)))))
    return 0
    return 0
}
func ViewPosition__m_setAllbinaryLayer_1__pO(this int64, p_allbinaryLayer int64) int64 {
    var l_allbinaryLayer int64 = p_allbinaryLayer
    _ = l_allbinaryLayer
        ViewPosition__uset_allbinaryLayer(this, l_allbinaryLayer)
    return 0
    return 0
}

