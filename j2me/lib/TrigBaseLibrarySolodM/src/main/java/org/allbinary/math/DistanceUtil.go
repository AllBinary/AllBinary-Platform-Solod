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

// jclass DistanceUtil extends Object
// jfield DistanceUtil mathUtil
var DistanceUtil__sinit int64 = 0
var DistanceUtil__sv_instance int64 = 0
func DistanceUtil__sget_instance() int64 {
    DistanceUtil__clinit()
    return DistanceUtil__sv_instance
    return 0
}
func DistanceUtil__sset_instance(v int64) int64 {
    DistanceUtil__clinit()
    DistanceUtil__sv_instance = v
    return v
    return 0
}
func DistanceUtil__clinit() int64 {
    if (DistanceUtil__sinit != 0) {
        return 0
    }
    DistanceUtil__sinit = 1
    Object__clinit()
    DistanceUtil__sv_instance = DistanceUtil__new_0()
    return 0
    return 0
}
func DistanceUtil__initFields(this int64) int64 {
    DistanceUtil__uset_mathUtil(this, MathUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DistanceUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DistanceUtil__initFields(this)
    return 0
}
func DistanceUtil__new_0() int64 {
    DistanceUtil__clinit()
    var this int64 = jnew(jcid_DistanceUtil, jsize_DistanceUtil)
    _ = this
    DistanceUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DistanceUtil__s_getInstance_0() int64 {
    DistanceUtil__clinit()
        return DistanceUtil__sget_instance()
    return 0
    return 0
}
func DistanceUtil__m_getDistance_4__pIIII(this int64, p_x1 int64, p_y1 int64, p_x2 int64, p_y2 int64) int64 {
    var l_x1 int64 = p_x1
    _ = l_x1
    var l_y1 int64 = p_y1
    _ = l_y1
    var l_x2 int64 = p_x2
    _ = l_x2
    var l_y2 int64 = p_y2
    _ = l_y2
        var l_dx int64 = ji(l_x1 - l_x2)
        _ = l_dx
        var l_dy int64 = ji(l_y1 - l_y2)
        _ = l_dy
        return jm_sqrt_1__hI(DistanceUtil__uget_mathUtil(this), ji((ji(l_dx * l_dx)) + (ji(l_dy * l_dy))))
    return 0
    return 0
}

