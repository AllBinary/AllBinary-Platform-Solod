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

// jclass UsernameValidator extends TextFieldItemValidator
var UsernameValidator__sinit int64 = 0
func UsernameValidator__clinit() int64 {
    if (UsernameValidator__sinit != 0) {
        return 0
    }
    UsernameValidator__sinit = 1
    TextFieldItemValidator__clinit()
    return 0
    return 0
}
func UsernameValidator__initFields(this int64) int64 {
    return 0
    return 0
}
func UsernameValidator__init_4(this int64, p_textFieldItem int64, p_min int64, p_max int64, p_allowOnEmpty int64) int64 {
    var l_textFieldItem int64 = p_textFieldItem
    _ = l_textFieldItem
    var l_min int64 = p_min
    _ = l_min
    var l_max int64 = p_max
    _ = l_max
    var l_allowOnEmpty int64 = p_allowOnEmpty
    _ = l_allowOnEmpty
        TextFieldItemValidator__init_4(this, l_textFieldItem, l_min, l_max, l_allowOnEmpty)
        if (jexc != 0) {
    return 0
    }
        UsernameValidator__initFields(this)
    return 0
    return 0
}
func UsernameValidator__new_4(p_textFieldItem int64, p_min int64, p_max int64, p_allowOnEmpty int64) int64 {
    UsernameValidator__clinit()
    var this int64 = jnew(jcid_UsernameValidator, jsize_UsernameValidator)
    _ = this
    UsernameValidator__init_4(this, p_textFieldItem, p_min, p_max, p_allowOnEmpty)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

