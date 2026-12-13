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
// jpackage org.allbinary.graphics.pipeline

// jclass RandomTranslation extends Object
var RandomTranslation__sinit int64 = 0
func RandomTranslation__clinit() int64 {
    if (RandomTranslation__sinit != 0) {
        return 0
    }
    RandomTranslation__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func RandomTranslation__initFields(this int64) int64 {
    return 0
    return 0
}
func RandomTranslation__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RandomTranslation__initFields(this)
    return 0
}
func RandomTranslation__new_0() int64 {
    RandomTranslation__clinit()
    var this int64 = jnew(jcid_RandomTranslation, jsize_RandomTranslation)
    _ = this
    RandomTranslation__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RandomTranslation__s_getInstance_2__pOI(p_vector int64, p_howMuch int64) int64 {
    RandomTranslation__clinit()
    var l_vector int64 = p_vector
    _ = l_vector
    var l_howMuch int64 = p_howMuch
    _ = l_howMuch
        var l_myRandomFactory int64 = MyRandomFactory__s_getInstance_0()
        _ = l_myRandomFactory
        if (jexc != 0) {
    return 0
    }
        var l_x int64 = ji(0 - jm_getNextInt_1__hI(l_myRandomFactory, l_howMuch))
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = jm_getNextInt_1__hI(l_myRandomFactory, l_howMuch)
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        var l_graphicsPipe int64 = BasicGraphicsPipeline__new_1(l_vector)
        _ = l_graphicsPipe
        if (jexc != 0) {
    return 0
    }
        jm_createMatrix_0(l_graphicsPipe)
        if (jexc != 0) {
    return 0
    }
        jm_translate_2__hII(l_graphicsPipe, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        return jm_getMatrix_0(l_graphicsPipe)
    return 0
    return 0
}

