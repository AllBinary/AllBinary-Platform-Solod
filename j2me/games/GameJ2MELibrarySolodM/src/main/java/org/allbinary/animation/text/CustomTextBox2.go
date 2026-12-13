// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.animation.text

// jclass CustomTextBox2 extends CustomTextBox
var CustomTextBox2__sinit int64 = 0
func CustomTextBox2__clinit() int64 {
    if (CustomTextBox2__sinit != 0) {
        return 0
    }
    CustomTextBox2__sinit = 1
    CustomTextBox__clinit()
    return 0
    return 0
}
func CustomTextBox2__initFields(this int64) int64 {
    return 0
    return 0
}
func CustomTextBox2__init_8(this int64, p_cmdListener int64, p_label int64, p_text int64, p_maxSize int64, p_constraints int64, p_font int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
    var l_label int64 = p_label
    _ = l_label
    var l_text int64 = p_text
    _ = l_text
    var l_maxSize int64 = p_maxSize
    _ = l_maxSize
    var l_constraints int64 = p_constraints
    _ = l_constraints
    var l_font int64 = p_font
    _ = l_font
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        CustomTextBox__init_8(this, l_cmdListener, l_label, l_text, l_maxSize, l_constraints, l_font, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        CustomTextBox2__initFields(this)
        jm_setFocus_1__hZ(jm_getTextFieldItem_0(this), 1)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox2__new_8(p_cmdListener int64, p_label int64, p_text int64, p_maxSize int64, p_constraints int64, p_font int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    CustomTextBox2__clinit()
    var this int64 = jnew(jcid_CustomTextBox2, jsize_CustomTextBox2)
    _ = this
    CustomTextBox2__init_8(this, p_cmdListener, p_label, p_text, p_maxSize, p_constraints, p_font, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

