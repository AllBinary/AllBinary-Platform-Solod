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
// jpackage org.allbinary.graphics.form.item.validation

// jclass NumberTextFieldItemValidator extends ValidatorBase
// jfield NumberTextFieldItemValidator textFieldItem min max maxChars
var NumberTextFieldItemValidator__sinit int64 = 0
func NumberTextFieldItemValidator__clinit() int64 {
    if (NumberTextFieldItemValidator__sinit != 0) {
        return 0
    }
    NumberTextFieldItemValidator__sinit = 1
    ValidatorBase__clinit()
    return 0
    return 0
}
func NumberTextFieldItemValidator__initFields(this int64) int64 {
    return 0
    return 0
}
func NumberTextFieldItemValidator__init_4(this int64, p_textFieldItem int64, p_maxChars int64, p_min int64, p_max int64) int64 {
    var l_textFieldItem int64 = p_textFieldItem
    _ = l_textFieldItem
    var l_maxChars int64 = p_maxChars
    _ = l_maxChars
    var l_min int64 = p_min
    _ = l_min
    var l_max int64 = p_max
    _ = l_max
    ValidatorBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NumberTextFieldItemValidator__initFields(this)
        NumberTextFieldItemValidator__uset_textFieldItem(this, l_textFieldItem)
        NumberTextFieldItemValidator__uset_min(this, l_min)
        NumberTextFieldItemValidator__uset_max(this, l_max)
        NumberTextFieldItemValidator__uset_maxChars(this, l_maxChars)
    return 0
    return 0
}
func NumberTextFieldItemValidator__new_4(p_textFieldItem int64, p_maxChars int64, p_min int64, p_max int64) int64 {
    NumberTextFieldItemValidator__clinit()
    var this int64 = jnew(jcid_NumberTextFieldItemValidator, jsize_NumberTextFieldItemValidator)
    _ = this
    NumberTextFieldItemValidator__init_4(this, p_textFieldItem, p_maxChars, p_min, p_max)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NumberTextFieldItemValidator__m_isNumberValid_1__pO(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        return jgetf_TRUE(BooleanFactory__s_getInstance_0())
    return 0
    return 0
}
func NumberTextFieldItemValidator__m_toNumberVector_1__pO(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        return BasicArrayListD__new_0()
    return 0
    return 0
}
func NumberTextFieldItemValidator__m_isValid_0(this int64) int64 {
        var l_result int64 = jgetf_TRUE(BooleanFactory__s_getInstance_0())
        _ = l_result
        if (jexc != 0) {
    return 0
    }
        var l_string int64 = jm_getString_0(NumberTextFieldItemValidator__uget_textFieldItem(this))
        _ = l_string
        if (jexc != 0) {
    return 0
    }
        var l_textLength int64 = jm_length_0(l_string)
        _ = l_textLength
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(l_textLength > 0)) && jt(jb(l_textLength < NumberTextFieldItemValidator__uget_maxChars(this))))) {
            for {
                Integer__s_parseInt_1__hS(jm_getString_0(NumberTextFieldItemValidator__uget_textFieldItem(this)))
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_NumberFormatException))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                l_result = jgetf_FALSE(BooleanFactory__s_getInstance_0())
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            if jt(jb(l_textLength < 1)) {
                l_result = jgetf_FALSE(BooleanFactory__s_getInstance_0())
                if (jexc != 0) {
    return 0
    }
            } else if jt(jb(l_textLength > NumberTextFieldItemValidator__uget_maxChars(this))) {
                l_result = jgetf_FALSE(BooleanFactory__s_getInstance_0())
                if (jexc != 0) {
    return 0
    }
            }
        }
        return l_result
    return 0
    return 0
}
func NumberTextFieldItemValidator__m_toList_0(this int64) int64 {
        var l_list int64 = BasicArrayListD__new_0()
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_string int64 = jm_getString_0(NumberTextFieldItemValidator__uget_textFieldItem(this))
        _ = l_string
        if (jexc != 0) {
    return 0
    }
        var l_textLength int64 = jm_length_0(l_string)
        _ = l_textLength
        if (jexc != 0) {
    return 0
    }
        var l_label int64 = jm_getLabel_0(NumberTextFieldItemValidator__uget_textFieldItem(this))
        _ = l_label
        if (jexc != 0) {
    return 0
    }
        var l_name int64 = jm_substring_2__hII(l_label, 0, ji(jm_length_0(l_label) - 2))
        _ = l_name
        if (jexc != 0) {
    return 0
    }
        var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
        _ = l_smallIntegerSingletonFactory
        if (jexc != 0) {
    return 0
    }
        var l_stringMaker int64 = StringMaker__new_0()
        _ = l_stringMaker
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(l_textLength > 0)) && jt(jb(l_textLength < NumberTextFieldItemValidator__uget_maxChars(this))))) {
            for {
                var l_number int64 = jm_createInstance_1__hI(l_smallIntegerSingletonFactory, Integer__s_parseInt_1__hS(jm_getString_0(NumberTextFieldItemValidator__uget_textFieldItem(this))))
                _ = l_number
                if (jexc != 0) {
    break
    }
                if jt(jb(jm_intValue_0(l_number) > NumberTextFieldItemValidator__uget_min(this))) {
                    jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                    if (jexc != 0) {
    break
    }
                    jm_add_1__hS(l_list, jm_toString_0(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_name), jr_literal(&jls_8b5371cf0ab3, " is to small"))))
                    if (jexc != 0) {
    break
    }
                } else if jt(jb(jm_intValue_0(l_number) > NumberTextFieldItemValidator__uget_max(this))) {
                    jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                    if (jexc != 0) {
    break
    }
                    jm_add_1__hS(l_list, jm_toString_0(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_name), jr_literal(&jls_7ea2edb66c00, " is to large"))))
                    if (jexc != 0) {
    break
    }
                }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_NumberFormatException))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                if (jexc != 0) {
    return 0
    }
                jm_add_1__hS(l_list, jm_toString_0(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_name), jr_literal(&jls_7d82bcded797, " is not a number"))))
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            if jt(jb(l_textLength < 1)) {
                jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                if (jexc != 0) {
    return 0
    }
                jm_add_1__hS(l_list, jm_toString_0(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_name), jr_literal(&jls_97d50d5bf099, " is to short"))))
                if (jexc != 0) {
    return 0
    }
            } else if jt(jb(l_textLength > NumberTextFieldItemValidator__uget_maxChars(this))) {
                jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                if (jexc != 0) {
    return 0
    }
                jm_add_1__hS(l_list, jm_toString_0(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_name), jr_literal(&jls_990e0cf3db82, " is to long"))))
                if (jexc != 0) {
    return 0
    }
            }
        }
        return l_list
    return 0
    return 0
}
var jls_8b5371cf0ab3 int64 = 0
var jls_7ea2edb66c00 int64 = 0
var jls_7d82bcded797 int64 = 0
var jls_97d50d5bf099 int64 = 0
var jls_990e0cf3db82 int64 = 0

