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

// jclass BasicTouchInputFactory extends Object
// jfield BasicTouchInputFactory logUtil SPECIAL_BUTTON_SEVEN_TESTING_ONLY SPECIAL_BUTTON_EIGHT_TESTING_ONLY SPECIAL_BUTTON_SIX SPECIAL_BUTTON_FIVE SPECIAL_BUTTON_FOUR SPECIAL_BUTTON_THREE SPECIAL_BUTTON_TWO SPECIAL_BUTTON_ONE UP LEFT RIGHT DOWN NONE initialized list
var BasicTouchInputFactory__sinit int64 = 0
var BasicTouchInputFactory__sv_instance int64 = 0
func BasicTouchInputFactory__sget_instance() int64 {
    BasicTouchInputFactory__clinit()
    return BasicTouchInputFactory__sv_instance
    return 0
}
func BasicTouchInputFactory__sset_instance(v int64) int64 {
    BasicTouchInputFactory__clinit()
    BasicTouchInputFactory__sv_instance = v
    return v
    return 0
}
func BasicTouchInputFactory__clinit() int64 {
    if (BasicTouchInputFactory__sinit != 0) {
        return 0
    }
    BasicTouchInputFactory__sinit = 1
    Object__clinit()
    BasicTouchInputFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func BasicTouchInputFactory__initFields(this int64) int64 {
    BasicTouchInputFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicTouchInputFactory__uset_initialized(this, 0)
    if (jexc != 0) {
        return 0
    }
    BasicTouchInputFactory__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicTouchInputFactory__s_getInstance_0() int64 {
    BasicTouchInputFactory__clinit()
        if jt(jb(BasicTouchInputFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            BasicTouchInputFactory__sset_instance(BasicTouchInputFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return BasicTouchInputFactory__sget_instance()
    return 0
    return 0
}
func BasicTouchInputFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicTouchInputFactory__initFields(this)
        var l_MAX int64 = jgetf_MAX(InputFactory__s_getInstance_0())
        _ = l_MAX
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_SPECIAL_BUTTON_SEVEN_TESTING_ONLY(this, TouchButtonInput__new_2(ji(l_MAX - 41), jr_literal(&jls_c0b7e8d879d6, "Button 7 - Testing Only May Cross Over Key Values")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_SPECIAL_BUTTON_EIGHT_TESTING_ONLY(this, TouchButtonInput__new_2(ji(l_MAX - 42), jr_literal(&jls_1c054f374350, "Button 8 - Testing Only May Cross Over Key Values")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_SPECIAL_BUTTON_SIX(this, TouchButtonInput__new_2(ji(l_MAX - 30), jr_literal(&jls_60baeb048440, "Button 6")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_SPECIAL_BUTTON_FIVE(this, TouchButtonInput__new_2(ji(l_MAX - 31), jr_literal(&jls_a56eba4928af, "Button 5")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_SPECIAL_BUTTON_FOUR(this, TouchButtonInput__new_2(ji(l_MAX - 32), jr_literal(&jls_3e94a85c238e, "Button 4")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_SPECIAL_BUTTON_THREE(this, TouchButtonInput__new_2(ji(l_MAX - 33), jr_literal(&jls_9c9de95198df, "Button 3")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_SPECIAL_BUTTON_TWO(this, TouchButtonInput__new_2(ji(l_MAX - 34), jr_literal(&jls_18d6a29d6fe5, "Button 2")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_SPECIAL_BUTTON_ONE(this, TouchButtonInput__new_2(ji(l_MAX - 35), jr_literal(&jls_2c5db524b998, "Button 1")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_UP(this, TouchButtonInput__new_2(ji(l_MAX - 36), jr_literal(&jls_1bb77ce2eb9a, "Up Button")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_LEFT(this, TouchButtonInput__new_2(ji(l_MAX - 37), jr_literal(&jls_163b4ba5c38d, "Left Button")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_RIGHT(this, TouchButtonInput__new_2(ji(l_MAX - 38), jr_literal(&jls_01100934afcd, "Right Button")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_DOWN(this, TouchButtonInput__new_2(ji(l_MAX - 39), jr_literal(&jls_0cd2a8416641, "Down Button")))
        if (jexc != 0) {
    return 0
    }
        BasicTouchInputFactory__uset_NONE(this, TouchButtonInput__new_2(ji(l_MAX - 40), jr_literal(&jls_fd8ebe3305cd, "No Button")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicTouchInputFactory__new_0() int64 {
    BasicTouchInputFactory__clinit()
    var this int64 = jnew(jcid_BasicTouchInputFactory, jsize_BasicTouchInputFactory)
    _ = this
    BasicTouchInputFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicTouchInputFactory__m_init_1__pO(this int64, p_inputToGameKeyMapping int64) int64 {
    var l_inputToGameKeyMapping int64 = p_inputToGameKeyMapping
    _ = l_inputToGameKeyMapping
        if jt(jnot(BasicTouchInputFactory__uget_initialized(this))) {
            BasicTouchInputFactory__uset_initialized(this, 1)
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_UP(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_LEFT(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_RIGHT(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_DOWN(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_TWO(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_FOUR(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_THREE(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_ONE(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_FIVE(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_SIX(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_SIX(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_SEVEN_TESTING_ONLY(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO(BasicTouchInputFactory__uget_list(this), BasicTouchInputFactory__uget_SPECIAL_BUTTON_EIGHT_TESTING_ONLY(this))
            if (jexc != 0) {
    return 0
    }
            jm_updateAllFromList_2__hOO(this, BasicTouchInputFactory__uget_list(this), l_inputToGameKeyMapping)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicTouchInputFactory__m_updateAll_1__pO(this int64, p_inputToGameKeyMapping int64) int64 {
    var l_inputToGameKeyMapping int64 = p_inputToGameKeyMapping
    _ = l_inputToGameKeyMapping
        jm_updateAllFromList_2__hOO(this, BasicTouchInputFactory__uget_list(this), l_inputToGameKeyMapping)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicTouchInputFactory__m_updateAllFromList_2__pOO(this int64, p_list int64, p_inputToGameKeyMapping int64) int64 {
    var l_list int64 = p_list
    _ = l_list
    var l_inputToGameKeyMapping int64 = p_inputToGameKeyMapping
    _ = l_inputToGameKeyMapping
        jm_putF_3__hSOS(BasicTouchInputFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_START_LABEL(CommonLabels__s_getInstance_0())), jm_size_0(l_list))), this, jr_literal(&jls_3c3a36149898, "updateAll"))
        if (jexc != 0) {
    return 0
    }
        var l_touchButtonInput int64 = 0
        _ = l_touchButtonInput
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N71622 bool = true
_ = jfirst_N71622
            for {
                if (!jfirst_N71622) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N71622 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_touchButtonInput = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            jm_update_1__hO__xInputToGameKeyMapping(l_touchButtonInput, l_inputToGameKeyMapping)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicTouchInputFactory__m_getList_0(this int64) int64 {
        return BasicTouchInputFactory__uget_list(this)
    return 0
    return 0
}
var jls_c0b7e8d879d6 int64 = 0
var jls_1c054f374350 int64 = 0
var jls_60baeb048440 int64 = 0
var jls_a56eba4928af int64 = 0
var jls_3e94a85c238e int64 = 0
var jls_9c9de95198df int64 = 0
var jls_18d6a29d6fe5 int64 = 0
var jls_2c5db524b998 int64 = 0
var jls_1bb77ce2eb9a int64 = 0
var jls_163b4ba5c38d int64 = 0
var jls_01100934afcd int64 = 0
var jls_0cd2a8416641 int64 = 0
var jls_fd8ebe3305cd int64 = 0
var jls_3c3a36149898 int64 = 0

