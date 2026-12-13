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
// jpackage org.allbinary.graphics

// jclass PointFactory extends Object
// jfield PointFactory ZERO_ZERO
var PointFactory__sinit int64 = 0
var PointFactory__sv_instance int64 = 0
func PointFactory__sget_instance() int64 {
    PointFactory__clinit()
    return PointFactory__sv_instance
    return 0
}
func PointFactory__sset_instance(v int64) int64 {
    PointFactory__clinit()
    PointFactory__sv_instance = v
    return v
    return 0
}
func PointFactory__clinit() int64 {
    if (PointFactory__sinit != 0) {
        return 0
    }
    PointFactory__sinit = 1
    Object__clinit()
    PointFactory__sv_instance = PointFactory__new_0()
    return 0
    return 0
}
func PointFactory__initFields(this int64) int64 {
    PointFactory__uset_ZERO_ZERO(this, jm_createXYZ_3__hIII(this, 0, 0, 0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PointFactory__s_getInstance_0() int64 {
    PointFactory__clinit()
        return PointFactory__sget_instance()
    return 0
    return 0
}
func PointFactory__m_init_0(this int64) int64 {
    return 0
    return 0
}
func PointFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PointFactory__initFields(this)
    return 0
    return 0
}
func PointFactory__new_0() int64 {
    PointFactory__clinit()
    var this int64 = jnew(jcid_PointFactory, jsize_PointFactory)
    _ = this
    PointFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PointFactory__m_createXY_2__pII(this int64, p_x int64, p_y int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        return GPoint__new_3(l_x, l_y, 0)
    return 0
    return 0
}
func PointFactory__m_createXYZ_3__pIII(this int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        return GPoint__new_3(l_x, l_y, l_z)
    return 0
    return 0
}

