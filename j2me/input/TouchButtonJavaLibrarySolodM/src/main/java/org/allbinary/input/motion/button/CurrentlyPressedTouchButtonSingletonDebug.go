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

// jclass CurrentlyPressedTouchButtonSingletonDebug extends CurrentlyPressedTouchButtonSingleton
// jfield CurrentlyPressedTouchButtonSingletonDebug string listString appendText PRESSED_AND_FIRED PRESSED_AND_NOT_FIRED ASSOCIATED_RELEASED_AND_FIRED RELEASED_AND_FIRED RELEASED_AND_FIRED_2 RELEASED_AND_NOT_FIRED
var CurrentlyPressedTouchButtonSingletonDebug__sinit int64 = 0
var CurrentlyPressedTouchButtonSingletonDebug__sv_instanceC int64 = 0
func CurrentlyPressedTouchButtonSingletonDebug__sget_instanceC() int64 {
    CurrentlyPressedTouchButtonSingletonDebug__clinit()
    return CurrentlyPressedTouchButtonSingletonDebug__sv_instanceC
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__sset_instanceC(v int64) int64 {
    CurrentlyPressedTouchButtonSingletonDebug__clinit()
    CurrentlyPressedTouchButtonSingletonDebug__sv_instanceC = v
    return v
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__clinit() int64 {
    if (CurrentlyPressedTouchButtonSingletonDebug__sinit != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__sinit = 1
    CurrentlyPressedTouchButtonSingleton__clinit()
    CurrentlyPressedTouchButtonSingletonDebug__sv_instanceC = CurrentlyPressedTouchButtonSingletonDebug__new_0()
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__initFields(this int64) int64 {
    CurrentlyPressedTouchButtonSingletonDebug__uset_string(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__uset_listString(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__uset_appendText(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__uset_PRESSED_AND_FIRED(this, jr_literal(&jls_99ec692e967f, "pressed & fired"))
    if (jexc != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__uset_PRESSED_AND_NOT_FIRED(this, jr_literal(&jls_37f8321e3a8d, "pressed in button but not fired"))
    if (jexc != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__uset_ASSOCIATED_RELEASED_AND_FIRED(this, jr_literal(&jls_87cb3f7ba374, "assoc. rel & fired"))
    if (jexc != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__uset_RELEASED_AND_FIRED(this, jr_literal(&jls_e73561ea96a6, "rel & fired 1"))
    if (jexc != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__uset_RELEASED_AND_FIRED_2(this, jr_literal(&jls_e0818b846808, "rel & fired 2"))
    if (jexc != 0) {
        return 0
    }
    CurrentlyPressedTouchButtonSingletonDebug__uset_RELEASED_AND_NOT_FIRED(this, jr_literal(&jls_bcbeec2ee3e5, "rel & not fired"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__init_0(this int64) int64 {
    CurrentlyPressedTouchButtonSingleton__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CurrentlyPressedTouchButtonSingletonDebug__initFields(this)
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__new_0() int64 {
    CurrentlyPressedTouchButtonSingletonDebug__clinit()
    var this int64 = jnew(jcid_CurrentlyPressedTouchButtonSingletonDebug, jsize_CurrentlyPressedTouchButtonSingletonDebug)
    _ = this
    CurrentlyPressedTouchButtonSingletonDebug__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__s_getInstance_0() int64 {
    CurrentlyPressedTouchButtonSingletonDebug__clinit()
        return CurrentlyPressedTouchButtonSingletonDebug__sget_instanceC()
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_appendTouchButtonInput_2__pSO(this int64, p_append int64, p_touchButtonInput int64) int64 {
    var l_append int64 = p_append
    _ = l_append
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(l_touchButtonInput))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_append)
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_appendText(this, jm_toString_0(l_stringBuffer))
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_string(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentlyPressedTouchButtonSingletonDebug__uget_listString(this)), CurrentlyPressedTouchButtonSingletonDebug__uget_appendText(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_append_1__pS(this int64, p_append int64) int64 {
    var l_append int64 = p_append
    _ = l_append
        CurrentlyPressedTouchButtonSingletonDebug__uset_appendText(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentlyPressedTouchButtonSingletonDebug__uget_appendText(this)), l_append)))
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_string(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentlyPressedTouchButtonSingletonDebug__uget_listString(this)), CurrentlyPressedTouchButtonSingletonDebug__uget_appendText(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_clearLog_2__pII(this int64, p_x int64, p_y int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        CurrentlyPressedTouchButtonSingletonDebug__uset_appendText(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), GPoint__s_toStringStatic_3__hIII(l_x, l_y, 0)), jgetf_SPACE(CommonSeps__s_getInstance_0()))))
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_string(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentlyPressedTouchButtonSingletonDebug__uget_listString(this)), CurrentlyPressedTouchButtonSingletonDebug__uget_appendText(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_releaseAndNotFired_0(this int64) int64 {
        jm_append_1__hS(this, CurrentlyPressedTouchButtonSingletonDebug__uget_RELEASED_AND_NOT_FIRED(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_releaseAndFired_1__pO(this int64, p_touchButtonInput int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
        jm_appendTouchButtonInput_2__hSO__xString_TouchButtonInput(this, CurrentlyPressedTouchButtonSingletonDebug__uget_RELEASED_AND_FIRED(this), l_touchButtonInput)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_releaseAndFired2_1__pO(this int64, p_touchButtonInput int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
        jm_appendTouchButtonInput_2__hSO__xString_TouchButtonInput(this, CurrentlyPressedTouchButtonSingletonDebug__uget_RELEASED_AND_FIRED_2(this), l_touchButtonInput)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_releaseAndFiredAssociated_1__pO(this int64, p_touchButtonInput int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
        jm_appendTouchButtonInput_2__hSO__xString_TouchButtonInput(this, CurrentlyPressedTouchButtonSingletonDebug__uget_ASSOCIATED_RELEASED_AND_FIRED(this), l_touchButtonInput)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_pressedAndFired_1__pO(this int64, p_touchButtonInput int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
        jm_appendTouchButtonInput_2__hSO__xString_TouchButtonInput(this, CurrentlyPressedTouchButtonSingletonDebug__uget_PRESSED_AND_FIRED(this), l_touchButtonInput)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_pressedAndNotFired_1__pO(this int64, p_touchButtonInput int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
        jm_appendTouchButtonInput_2__hSO__xString_TouchButtonInput(this, CurrentlyPressedTouchButtonSingletonDebug__uget_PRESSED_AND_NOT_FIRED(this), l_touchButtonInput)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_removeAt_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        var l_touchButtonInput int64 = CurrentlyPressedTouchButtonSingleton__m_removeAt_1__hI(this, l_index)
        _ = l_touchButtonInput
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_listString(this, jm_toString_0(CurrentlyPressedTouchButtonSingletonDebug__uget_list(this)))
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_string(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentlyPressedTouchButtonSingletonDebug__uget_listString(this)), CurrentlyPressedTouchButtonSingletonDebug__uget_appendText(this))))
        if (jexc != 0) {
    return 0
    }
        return l_touchButtonInput
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_remove_1__pO(this int64, p_touchButtonInput int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
        var l_isRemoved int64 = CurrentlyPressedTouchButtonSingleton__m_remove_1__hO__xTouchButtonInput(this, l_touchButtonInput)
        _ = l_isRemoved
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_listString(this, jm_toString_0(CurrentlyPressedTouchButtonSingletonDebug__uget_list(this)))
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_string(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentlyPressedTouchButtonSingletonDebug__uget_listString(this)), CurrentlyPressedTouchButtonSingletonDebug__uget_appendText(this))))
        if (jexc != 0) {
    return 0
    }
        return l_isRemoved
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_add_1__pO(this int64, p_touchButtonInput int64) int64 {
    var l_touchButtonInput int64 = p_touchButtonInput
    _ = l_touchButtonInput
        CurrentlyPressedTouchButtonSingleton__m_add_1__hO__xTouchButtonInput(this, l_touchButtonInput)
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_listString(this, jm_toString_0(CurrentlyPressedTouchButtonSingletonDebug__uget_list(this)))
        if (jexc != 0) {
    return 0
    }
        CurrentlyPressedTouchButtonSingletonDebug__uset_string(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentlyPressedTouchButtonSingletonDebug__uget_listString(this)), CurrentlyPressedTouchButtonSingletonDebug__uget_appendText(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentlyPressedTouchButtonSingletonDebug__m_toString_0(this int64) int64 {
        return CurrentlyPressedTouchButtonSingletonDebug__uget_string(this)
    return 0
    return 0
}
var jls_99ec692e967f int64 = 0
var jls_37f8321e3a8d int64 = 0
var jls_87cb3f7ba374 int64 = 0
var jls_e73561ea96a6 int64 = 0
var jls_e0818b846808 int64 = 0
var jls_bcbeec2ee3e5 int64 = 0

