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
// jfield TouchScreenFactory logUtil touch multiTouch multiTouchDistinct touchScreenType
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
    TouchScreenFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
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
        for {
            jm_setTouch_1__hZ(this, 1)
            if (jexc != 0) {
    break
    }
            jm_setMultiTouch_1__hZ(this, 0)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(TouchScreenFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), TouchScreenFactory__sget_SINGLETON(), jgetf_GET_INSTANCE(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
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
func TouchScreenFactory__m_setMultiTouch_1__pZ(this int64, p_multiTouch int64) int64 {
    var l_multiTouch int64 = p_multiTouch
    _ = l_multiTouch
        TouchScreenFactory__uset_multiTouch(this, l_multiTouch)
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
        TouchScreenFactory__uset_touch(this, l_touch)
    return 0
    return 0
}
func TouchScreenFactory__m_isTouch_0(this int64) int64 {
        return TouchScreenFactory__uget_touch(this)
    return 0
    return 0
}
func TouchScreenFactory__m_setMultiTouchDistinct_1__pZ(this int64, p_multiTouchDistinct int64) int64 {
    var l_multiTouchDistinct int64 = p_multiTouchDistinct
    _ = l_multiTouchDistinct
        TouchScreenFactory__uset_multiTouchDistinct(this, l_multiTouchDistinct)
    return 0
    return 0
}
func TouchScreenFactory__m_isMultiTouchDistinct_0(this int64) int64 {
        return TouchScreenFactory__uget_multiTouchDistinct(this)
    return 0
    return 0
}
func TouchScreenFactory__m_setTouchScreenType_1__pO(this int64, p_touchScreenType int64) int64 {
    var l_touchScreenType int64 = p_touchScreenType
    _ = l_touchScreenType
        TouchScreenFactory__uset_touchScreenType(this, l_touchScreenType)
    return 0
    return 0
}
func TouchScreenFactory__m_getTouchScreenType_0(this int64) int64 {
        return TouchScreenFactory__uget_touchScreenType(this)
    return 0
    return 0
}
func TouchScreenFactory__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a577138d978e, "TouchScreen: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isTouch_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f7c1d9d60a77, " MultiTouch: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isMultiTouch_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_764744298c2d, " Distinct MultiTouch: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isMultiTouchDistinct_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c44f25c9e4db, " TouchScreenType: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(StringUtil__s_getInstance_0(), jm_getTouchScreenType_0(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_a577138d978e int64 = 0
var jls_f7c1d9d60a77 int64 = 0
var jls_764744298c2d int64 = 0
var jls_c44f25c9e4db int64 = 0

