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
// jpackage org.allbinary.layer.event

// jclass ScrollMapEvent extends AllBinaryEventObject
// jfield ScrollMapEvent dx dy
var ScrollMapEvent__sinit int64 = 0
func ScrollMapEvent__clinit() int64 {
    if (ScrollMapEvent__sinit != 0) {
        return 0
    }
    ScrollMapEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func ScrollMapEvent__initFields(this int64) int64 {
    return 0
    return 0
}
func ScrollMapEvent__init_1(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        AllBinaryEventObject__init_1(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
        ScrollMapEvent__initFields(this)
    return 0
    return 0
}
func ScrollMapEvent__new_1(p_anyType int64) int64 {
    ScrollMapEvent__clinit()
    var this int64 = jnew(jcid_ScrollMapEvent, jsize_ScrollMapEvent)
    _ = this
    ScrollMapEvent__init_1(this, p_anyType)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollMapEvent__m_setDx_1__pI(this int64, p_dx int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
        ScrollMapEvent__uset_dx(this, l_dx)
    return 0
    return 0
}
func ScrollMapEvent__m_getDx_0(this int64) int64 {
        return ScrollMapEvent__uget_dx(this)
    return 0
    return 0
}
func ScrollMapEvent__m_setDy_1__pI(this int64, p_dy int64) int64 {
    var l_dy int64 = p_dy
    _ = l_dy
        ScrollMapEvent__uset_dy(this, l_dy)
    return 0
    return 0
}
func ScrollMapEvent__m_getDy_0(this int64) int64 {
        return ScrollMapEvent__uget_dy(this)
    return 0
    return 0
}
func ScrollMapEvent__m_setDxDy_2__pII(this int64, p_dx int64, p_dy int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        ScrollMapEvent__uset_dx(this, l_dx)
        ScrollMapEvent__uset_dy(this, l_dy)
    return 0
    return 0
}

