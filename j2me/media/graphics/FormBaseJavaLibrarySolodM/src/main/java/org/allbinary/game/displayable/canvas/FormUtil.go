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
// jpackage org.allbinary.game.displayable.canvas

// jclass FormUtil extends Object
var FormUtil__sinit int64 = 0
var FormUtil__sv_instance int64 = 0
func FormUtil__sget_instance() int64 {
    FormUtil__clinit()
    return FormUtil__sv_instance
    return 0
}
func FormUtil__sset_instance(v int64) int64 {
    FormUtil__clinit()
    FormUtil__sv_instance = v
    return v
    return 0
}
func FormUtil__clinit() int64 {
    if (FormUtil__sinit != 0) {
        return 0
    }
    FormUtil__sinit = 1
    Object__clinit()
    FormUtil__sv_instance = FormUtil__new_0()
    return 0
    return 0
}
func FormUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func FormUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return FormUtil__initFields(this)
    return 0
}
func FormUtil__new_0() int64 {
    FormUtil__clinit()
    var this int64 = jnew(jcid_FormUtil, jsize_FormUtil)
    _ = this
    FormUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FormUtil__s_getInstance_0() int64 {
    FormUtil__clinit()
        return FormUtil__sget_instance()
    return 0
    return 0
}
func FormUtil__m_createFormRectangle_0(this int64) int64 {
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        var l_rectangle int64 = Rectangle__new_3(jm_createXY_2__hII(l_pointFactory, 30, 10), ji(jm_getLastWidth_0(l_displayInfo) - 30), ji(jm_getLastHeight_0(l_displayInfo) - 35))
        _ = l_rectangle
        if (jexc != 0) {
    return 0
    }
        return l_rectangle
    return 0
    return 0
}

