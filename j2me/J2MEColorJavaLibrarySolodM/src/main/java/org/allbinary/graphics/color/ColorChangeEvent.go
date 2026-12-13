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
// jpackage org.allbinary.graphics.color

// jclass ColorChangeEvent extends AllBinaryEventObject
// jfield ColorChangeEvent basicColor
var ColorChangeEvent__sinit int64 = 0
func ColorChangeEvent__clinit() int64 {
    if (ColorChangeEvent__sinit != 0) {
        return 0
    }
    ColorChangeEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func ColorChangeEvent__initFields(this int64) int64 {
    ColorChangeEvent__uset_basicColor(this, jgetf_WHITE(BasicColorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ColorChangeEvent__init_1(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        AllBinaryEventObject__init_1(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
        ColorChangeEvent__initFields(this)
    return 0
    return 0
}
func ColorChangeEvent__new_1(p_anyType int64) int64 {
    ColorChangeEvent__clinit()
    var this int64 = jnew(jcid_ColorChangeEvent, jsize_ColorChangeEvent)
    _ = this
    ColorChangeEvent__init_1(this, p_anyType)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ColorChangeEvent__m_setBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        ColorChangeEvent__uset_basicColor(this, l_basicColor)
    return 0
    return 0
}
func ColorChangeEvent__m_getBasicColorP_0(this int64) int64 {
        return ColorChangeEvent__uget_basicColor(this)
    return 0
    return 0
}

