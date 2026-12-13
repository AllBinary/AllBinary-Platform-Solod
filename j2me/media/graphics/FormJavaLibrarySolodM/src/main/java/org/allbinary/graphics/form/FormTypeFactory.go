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
// jpackage org.allbinary.graphics.form

// jclass FormTypeFactory extends Object
// jfield FormTypeFactory UNK NULL_FORM_TYPE TEMP_HORIZONTAL_FORM HORIZONTAL_FORM VERTICAL_CENTER_FORM
var FormTypeFactory__sinit int64 = 0
var FormTypeFactory__sv_instance int64 = 0
func FormTypeFactory__sget_instance() int64 {
    FormTypeFactory__clinit()
    return FormTypeFactory__sv_instance
    return 0
}
func FormTypeFactory__sset_instance(v int64) int64 {
    FormTypeFactory__clinit()
    FormTypeFactory__sv_instance = v
    return v
    return 0
}
func FormTypeFactory__clinit() int64 {
    if (FormTypeFactory__sinit != 0) {
        return 0
    }
    FormTypeFactory__sinit = 1
    Object__clinit()
    FormTypeFactory__sv_instance = FormTypeFactory__new_0()
    return 0
    return 0
}
func FormTypeFactory__initFields(this int64) int64 {
    FormTypeFactory__uset_UNK(this, jr_literal(&jls_b58b84e49e0f, "Unknown FormType"))
    if (jexc != 0) {
        return 0
    }
    FormTypeFactory__uset_NULL_FORM_TYPE(this, FormType__new_1(jgetf_NULL_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    FormTypeFactory__uset_TEMP_HORIZONTAL_FORM(this, FormType__new_1(jr_literal(&jls_1162b9933af7, "TempHorizontal")))
    if (jexc != 0) {
        return 0
    }
    FormTypeFactory__uset_HORIZONTAL_FORM(this, FormType__new_1(jr_literal(&jls_9b7b67395cc0, "Horizontal")))
    if (jexc != 0) {
        return 0
    }
    FormTypeFactory__uset_VERTICAL_CENTER_FORM(this, FormType__new_1(jr_literal(&jls_ed10a931ea19, "Vertical")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func FormTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return FormTypeFactory__initFields(this)
    return 0
}
func FormTypeFactory__new_0() int64 {
    FormTypeFactory__clinit()
    var this int64 = jnew(jcid_FormTypeFactory, jsize_FormTypeFactory)
    _ = this
    FormTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FormTypeFactory__s_getInstance_0() int64 {
    FormTypeFactory__clinit()
        return FormTypeFactory__sget_instance()
    return 0
    return 0
}
func FormTypeFactory__m_getFormType_0(this int64) int64 {
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        var l_formType int64 = 0
        _ = l_formType
        if jt(jm_isPortrait_0(l_displayInfo)) {
            l_formType = FormTypeFactory__uget_VERTICAL_CENTER_FORM(this)
        } else {
            l_formType = FormTypeFactory__uget_HORIZONTAL_FORM(this)
        }
        return l_formType
    return 0
    return 0
}
var jls_b58b84e49e0f int64 = 0
var jls_1162b9933af7 int64 = 0
var jls_9b7b67395cc0 int64 = 0
var jls_ed10a931ea19 int64 = 0

