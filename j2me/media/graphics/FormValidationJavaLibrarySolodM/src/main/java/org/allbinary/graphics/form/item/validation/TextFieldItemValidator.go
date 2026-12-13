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

// jclass TextFieldItemValidator extends ValidatorBase
// jfield TextFieldItemValidator textFieldItem min max allowOnEmpty
var TextFieldItemValidator__sinit int64 = 0
func TextFieldItemValidator__clinit() int64 {
    if (TextFieldItemValidator__sinit != 0) {
        return 0
    }
    TextFieldItemValidator__sinit = 1
    ValidatorBase__clinit()
    return 0
    return 0
}
func TextFieldItemValidator__initFields(this int64) int64 {
    return 0
    return 0
}
func TextFieldItemValidator__init_4(this int64, p_textFieldItem int64, p_min int64, p_max int64, p_allowOnEmpty int64) int64 {
    var l_textFieldItem int64 = p_textFieldItem
    _ = l_textFieldItem
    var l_min int64 = p_min
    _ = l_min
    var l_max int64 = p_max
    _ = l_max
    var l_allowOnEmpty int64 = p_allowOnEmpty
    _ = l_allowOnEmpty
    ValidatorBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TextFieldItemValidator__initFields(this)
        TextFieldItemValidator__uset_textFieldItem(this, l_textFieldItem)
        TextFieldItemValidator__uset_min(this, l_min)
        TextFieldItemValidator__uset_max(this, l_max)
        TextFieldItemValidator__uset_allowOnEmpty(this, l_allowOnEmpty)
    return 0
    return 0
}
func TextFieldItemValidator__new_4(p_textFieldItem int64, p_min int64, p_max int64, p_allowOnEmpty int64) int64 {
    TextFieldItemValidator__clinit()
    var this int64 = jnew(jcid_TextFieldItemValidator, jsize_TextFieldItemValidator)
    _ = this
    TextFieldItemValidator__init_4(this, p_textFieldItem, p_min, p_max, p_allowOnEmpty)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TextFieldItemValidator__m_isValid_0(this int64) int64 {
        var l_booleanFactory int64 = BooleanFactory__s_getInstance_0()
        _ = l_booleanFactory
        if (jexc != 0) {
    return 0
    }
        var l_result int64 = jgetf_TRUE(l_booleanFactory)
        _ = l_result
        var l_string int64 = jm_getString_0(TextFieldItemValidator__uget_textFieldItem(this))
        _ = l_string
        if (jexc != 0) {
    return 0
    }
        var l_textLength int64 = jm_length_0(l_string)
        _ = l_textLength
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt((jb(jt(jb(l_textLength == 0)) && jt(TextFieldItemValidator__uget_allowOnEmpty(this))))) || jt(jb(jt(jb(l_textLength > TextFieldItemValidator__uget_min(this))) && jt(jb(l_textLength < TextFieldItemValidator__uget_max(this))))))) {
        } else {
            if jt(jb(l_textLength < TextFieldItemValidator__uget_min(this))) {
                l_result = jgetf_FALSE(l_booleanFactory)
            } else if jt(jb(l_textLength > TextFieldItemValidator__uget_max(this))) {
                l_result = jgetf_FALSE(l_booleanFactory)
            }
        }
        return l_result
    return 0
    return 0
}
func TextFieldItemValidator__m_toList_0(this int64) int64 {
        var l_list int64 = BasicArrayListD__new_0()
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_string int64 = jm_getString_0(TextFieldItemValidator__uget_textFieldItem(this))
        _ = l_string
        if (jexc != 0) {
    return 0
    }
        var l_textLength int64 = jm_length_0(l_string)
        _ = l_textLength
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(l_textLength > TextFieldItemValidator__uget_min(this))) && jt(jb(l_textLength < TextFieldItemValidator__uget_max(this))))) {
        } else {
            var l_label int64 = jm_getLabel_0(TextFieldItemValidator__uget_textFieldItem(this))
            _ = l_label
            if (jexc != 0) {
    return 0
    }
            var l_name int64 = jm_substring_2__hII(l_label, 0, ji(jm_length_0(l_label) - 2))
            _ = l_name
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_textLength < TextFieldItemValidator__uget_min(this))) {
                jm_add_1__hS(l_list, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_name), jr_literal(&jls_97d50d5bf099, " is to short"))))
                if (jexc != 0) {
    return 0
    }
            } else if jt(jb(l_textLength > TextFieldItemValidator__uget_max(this))) {
                jm_add_1__hS(l_list, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_name), jr_literal(&jls_990e0cf3db82, " is to long"))))
                if (jexc != 0) {
    return 0
    }
            }
        }
        return l_list
    return 0
    return 0
}
var jls_97d50d5bf099 int64 = 0
var jls_990e0cf3db82 int64 = 0

