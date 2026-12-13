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
// jpackage org.allbinary.input.motion.button

// jclass TouchScreenFactory extends Object
// jfield TouchScreenFactory multiTouch touch touchScreenType
var TouchScreenFactory__sinit int64 = 0
var TouchScreenFactory__sv_SINGLETON int64 = 0
func TouchScreenFactory__sget_SINGLETON() int64 {
    TouchScreenFactory__clinit()
    return TouchScreenFactory__sv_SINGLETON
    return 0
}
func TouchScreenFactory__sset_SINGLETON(v int64) int64 {
    TouchScreenFactory__clinit()
    TouchScreenFactory__sv_SINGLETON = v
    return v
    return 0
}
func TouchScreenFactory__clinit() int64 {
    if (TouchScreenFactory__sinit != 0) {
        return 0
    }
    TouchScreenFactory__sinit = 1
    Object__clinit()
    TouchScreenFactory__sv_SINGLETON = TouchScreenFactory__new_0()
    return 0
    return 0
}
func TouchScreenFactory__initFields(this int64) int64 {
    TouchScreenFactory__uset_touchScreenType(this, jgetf_NOTOUCH(TouchScreenTypesFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TouchScreenFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchScreenFactory__initFields(this)
    return 0
    return 0
}
func TouchScreenFactory__new_0() int64 {
    TouchScreenFactory__clinit()
    var this int64 = jnew(jcid_TouchScreenFactory, jsize_TouchScreenFactory)
    _ = this
    TouchScreenFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TouchScreenFactory__s_getInstance_0() int64 {
    TouchScreenFactory__clinit()
        return TouchScreenFactory__sget_SINGLETON()
    return 0
    return 0
}
func TouchScreenFactory__m_isMultiTouch_0(this int64) int64 {
        return TouchScreenFactory__uget_multiTouch(this)
    return 0
    return 0
}
func TouchScreenFactory__m_setTouch_1__pZ(this int64, p_touch int64) int64 {
    var l_touch int64 = p_touch
    _ = l_touch
    return 0
    return 0
}
func TouchScreenFactory__m_isTouch_0(this int64) int64 {
        return TouchScreenFactory__uget_touch(this)
    return 0
    return 0
}
func TouchScreenFactory__m_getTouchScreenType_0(this int64) int64 {
        return TouchScreenFactory__uget_touchScreenType(this)
    return 0
    return 0
}

