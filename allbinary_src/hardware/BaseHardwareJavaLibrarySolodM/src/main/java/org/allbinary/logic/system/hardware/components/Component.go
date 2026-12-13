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
// jpackage org.allbinary.logic.system.hardware.components

// jclass Component extends Object
// jfield Component name
var Component__sinit int64 = 0
func Component__clinit() int64 {
    if (Component__sinit != 0) {
        return 0
    }
    Component__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func Component__initFields(this int64) int64 {
    return 0
    return 0
}
func Component__init_1(this int64, p_componentName int64) int64 {
    var l_componentName int64 = p_componentName
    _ = l_componentName
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Component__initFields(this)
        Component__uset_name(this, l_componentName)
    return 0
    return 0
}
func Component__new_1(p_componentName int64) int64 {
    Component__clinit()
    var this int64 = jnew(jcid_Component, jsize_Component)
    _ = this
    Component__init_1(this, p_componentName)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Component__m_toString_0(this int64) int64 {
        return Component__uget_name(this)
    return 0
    return 0
}

