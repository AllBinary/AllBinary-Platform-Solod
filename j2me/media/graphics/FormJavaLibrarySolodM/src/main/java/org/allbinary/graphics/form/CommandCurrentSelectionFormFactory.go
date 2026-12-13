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

// jclass CommandCurrentSelectionFormFactory extends Object
var CommandCurrentSelectionFormFactory__sinit int64 = 0
func CommandCurrentSelectionFormFactory__clinit() int64 {
    if (CommandCurrentSelectionFormFactory__sinit != 0) {
        return 0
    }
    CommandCurrentSelectionFormFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CommandCurrentSelectionFormFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func CommandCurrentSelectionFormFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CommandCurrentSelectionFormFactory__initFields(this)
    return 0
}
func CommandCurrentSelectionFormFactory__new_0() int64 {
    CommandCurrentSelectionFormFactory__clinit()
    var this int64 = jnew(jcid_CommandCurrentSelectionFormFactory, jsize_CommandCurrentSelectionFormFactory)
    _ = this
    CommandCurrentSelectionFormFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CommandCurrentSelectionFormFactory__s_getInstance_8__pSAOOIZOO(p_title int64, p_items int64, p_rectangle int64, p_formType int64, p_border int64, p_moveForSmallScreen int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    CommandCurrentSelectionFormFactory__clinit()
    var l_title int64 = p_title
    _ = l_title
    var l_items int64 = p_items
    _ = l_items
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
    var l_formType int64 = p_formType
    _ = l_formType
    var l_border int64 = p_border
    _ = l_border
    var l_moveForSmallScreen int64 = p_moveForSmallScreen
    _ = l_moveForSmallScreen
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        if jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_TOUCH_ENABLED(TouchFeatureFactory__s_getInstance_0()))) {
            var l_scrollSelectionForm int64 = CommandCurrentSelectionForm__new_6(l_title, l_items, l_border, l_moveForSmallScreen, l_backgroundBasicColor, l_foregroundBasicColor)
            _ = l_scrollSelectionForm
            if (jexc != 0) {
    return 0
    }
            jm_init_2__hOO__xRectangle_FormType(l_scrollSelectionForm, l_rectangle, l_formType)
            if (jexc != 0) {
    return 0
    }
            return l_scrollSelectionForm
        } else {
            return ScrollSelectionFormNoneFactory__s_getInstance_0()
        }
    return 0
    return 0
}

