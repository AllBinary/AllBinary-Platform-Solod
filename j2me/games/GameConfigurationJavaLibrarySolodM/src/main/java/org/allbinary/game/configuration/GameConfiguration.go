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
// jpackage org.allbinary.game.configuration

// jclass GameConfiguration extends Object
// jfield GameConfiguration name defaultValue value minValue maxValue modifiable
var GameConfiguration__sinit int64 = 0
var GameConfiguration__sv_MIN_VALUE int64 = 0
func GameConfiguration__sget_MIN_VALUE() int64 {
    GameConfiguration__clinit()
    return GameConfiguration__sv_MIN_VALUE
    return 0
}
func GameConfiguration__sset_MIN_VALUE(v int64) int64 {
    GameConfiguration__clinit()
    GameConfiguration__sv_MIN_VALUE = v
    return v
    return 0
}
func GameConfiguration__clinit() int64 {
    if (GameConfiguration__sinit != 0) {
        return 0
    }
    GameConfiguration__sinit = 1
    Object__clinit()
    GameConfiguration__sv_MIN_VALUE = Integer__new_1(Integer__sget_MIN_VALUE())
    return 0
    return 0
}
func GameConfiguration__initFields(this int64) int64 {
    GameConfiguration__uset_name(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    GameConfiguration__uset_defaultValue(this, jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0))
    if (jexc != 0) {
        return 0
    }
    GameConfiguration__uset_value(this, GameConfiguration__sget_MIN_VALUE())
    if (jexc != 0) {
        return 0
    }
    GameConfiguration__uset_minValue(this, GameConfiguration__uget_defaultValue(this))
    if (jexc != 0) {
        return 0
    }
    GameConfiguration__uset_maxValue(this, GameConfiguration__uget_defaultValue(this))
    if (jexc != 0) {
        return 0
    }
    GameConfiguration__uset_modifiable(this, jgetf_TRUE(BooleanFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameConfiguration__init_4(this int64, p_name int64, p_defaultValue int64, p_minValue int64, p_maxValue int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_defaultValue int64 = p_defaultValue
    _ = l_defaultValue
    var l_minValue int64 = p_minValue
    _ = l_minValue
    var l_maxValue int64 = p_maxValue
    _ = l_maxValue
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameConfiguration__initFields(this)
        jm_setName_1__hS(this, l_name)
        if (jexc != 0) {
    return 0
    }
        jm_setDefaultValue_1__hO__xInteger(this, l_defaultValue)
        if (jexc != 0) {
    return 0
    }
        GameConfiguration__uset_value(this, jm_getDefaultValue_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_setMinValue_1__hO__xInteger(this, l_minValue)
        if (jexc != 0) {
    return 0
    }
        jm_setMaxValue_1__hO__xInteger(this, l_maxValue)
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hSO(jm_getHashtable_0(GameConfigurationSingleton__s_getInstance_0()), jm_getName_0(this), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameConfiguration__new_4(p_name int64, p_defaultValue int64, p_minValue int64, p_maxValue int64) int64 {
    GameConfiguration__clinit()
    var this int64 = jnew(jcid_GameConfiguration, jsize_GameConfiguration)
    _ = this
    GameConfiguration__init_4(this, p_name, p_defaultValue, p_minValue, p_maxValue)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameConfiguration__m_setValue_1__pO(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        if jt(jb(GameConfiguration__uget_value(this) != l_value)) {
            var l_oldValue int64 = GameConfiguration__uget_value(this)
            _ = l_oldValue
            GameConfiguration__uset_value(this, l_value)
            jm_fireEvent_1__hO__xGameFeatureEvent(GameFeatureEventHandler__s_getInstance_0(), GameFeatureEvent__new_2(this, jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), GameConfiguration__uget_name(this)), jr_literal(&jls_2cd50c1385f9, " value: from: ")), jm_intValue_0(l_oldValue)), jr_literal(&jls_4dba4508d7a3, " to ")), jm_intValue_0(GameConfiguration__uget_value(this))))))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameConfiguration__m_getValue_0(this int64) int64 {
        return GameConfiguration__uget_value(this)
    return 0
    return 0
}
func GameConfiguration__m_setMaxValue_1__pO(this int64, p_maxValue int64) int64 {
    var l_maxValue int64 = p_maxValue
    _ = l_maxValue
        GameConfiguration__uset_maxValue(this, l_maxValue)
    return 0
    return 0
}
func GameConfiguration__m_getMaxValue_0(this int64) int64 {
        return GameConfiguration__uget_maxValue(this)
    return 0
    return 0
}
func GameConfiguration__m_setMinValue_1__pO(this int64, p_minValue int64) int64 {
    var l_minValue int64 = p_minValue
    _ = l_minValue
        GameConfiguration__uset_minValue(this, l_minValue)
    return 0
    return 0
}
func GameConfiguration__m_getMinValue_0(this int64) int64 {
        return GameConfiguration__uget_minValue(this)
    return 0
    return 0
}
func GameConfiguration__m_setName_1__pS(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
        GameConfiguration__uset_name(this, l_name)
    return 0
    return 0
}
func GameConfiguration__m_getName_0(this int64) int64 {
        return GameConfiguration__uget_name(this)
    return 0
    return 0
}
func GameConfiguration__m_setDefaultValue_1__pO(this int64, p_defaultValue int64) int64 {
    var l_defaultValue int64 = p_defaultValue
    _ = l_defaultValue
        GameConfiguration__uset_defaultValue(this, l_defaultValue)
    return 0
    return 0
}
func GameConfiguration__m_getDefaultValue_0(this int64) int64 {
        return GameConfiguration__uget_defaultValue(this)
    return 0
    return 0
}
func GameConfiguration__m_setDefault_0(this int64) int64 {
        jm_setValue_1__hO(this, jm_getDefaultValue_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameConfiguration__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_06c189f44fdc, "Name: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, GameConfiguration__uget_name(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_539b11bbdb05, " Min: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getMinValue_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_509834c152d7, " Max: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getMaxValue_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7f095bf18c67, " Value: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_91bcbec23769, " Default: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getDefaultValue_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_79a5d9ea3f2e, " Modifiable: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_booleanValue_0(jm_isModifiable_0(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func GameConfiguration__m_setModifiable_1__pO(this int64, p_modifiable int64) int64 {
    var l_modifiable int64 = p_modifiable
    _ = l_modifiable
        GameConfiguration__uset_modifiable(this, l_modifiable)
    return 0
    return 0
}
func GameConfiguration__m_isModifiable_0(this int64) int64 {
        return GameConfiguration__uget_modifiable(this)
    return 0
    return 0
}
var jls_2cd50c1385f9 int64 = 0
var jls_4dba4508d7a3 int64 = 0
var jls_06c189f44fdc int64 = 0
var jls_539b11bbdb05 int64 = 0
var jls_509834c152d7 int64 = 0
var jls_7f095bf18c67 int64 = 0
var jls_91bcbec23769 int64 = 0
var jls_79a5d9ea3f2e int64 = 0

