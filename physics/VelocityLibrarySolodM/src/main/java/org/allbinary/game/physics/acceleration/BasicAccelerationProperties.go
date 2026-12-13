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
// jpackage org.allbinary.game.physics.acceleration

// jclass BasicAccelerationProperties extends Object
// jfield BasicAccelerationProperties forward reverse
var BasicAccelerationProperties__sinit int64 = 0
func BasicAccelerationProperties__clinit() int64 {
    if (BasicAccelerationProperties__sinit != 0) {
        return 0
    }
    BasicAccelerationProperties__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicAccelerationProperties__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicAccelerationProperties__init_2(this int64, p_forward int64, p_reverse int64) int64 {
    var l_forward int64 = p_forward
    _ = l_forward
    var l_reverse int64 = p_reverse
    _ = l_reverse
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicAccelerationProperties__initFields(this)
        jm_setForward_1__hI(this, l_forward)
        if (jexc != 0) {
    return 0
    }
        jm_setReverse_1__hI(this, l_reverse)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicAccelerationProperties__new_2(p_forward int64, p_reverse int64) int64 {
    BasicAccelerationProperties__clinit()
    var this int64 = jnew(jcid_BasicAccelerationProperties, jsize_BasicAccelerationProperties)
    _ = this
    BasicAccelerationProperties__init_2(this, p_forward, p_reverse)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicAccelerationProperties__m_setReverse_1__pI(this int64, p_reverse int64) int64 {
    var l_reverse int64 = p_reverse
    _ = l_reverse
        BasicAccelerationProperties__uset_reverse(this, l_reverse)
    return 0
    return 0
}
func BasicAccelerationProperties__m_getReverse_0(this int64) int64 {
        return BasicAccelerationProperties__uget_reverse(this)
    return 0
    return 0
}
func BasicAccelerationProperties__m_setForward_1__pI(this int64, p_forward int64) int64 {
    var l_forward int64 = p_forward
    _ = l_forward
        BasicAccelerationProperties__uset_forward(this, l_forward)
    return 0
    return 0
}
func BasicAccelerationProperties__m_getForward_0(this int64) int64 {
        return BasicAccelerationProperties__uget_forward(this)
    return 0
    return 0
}

