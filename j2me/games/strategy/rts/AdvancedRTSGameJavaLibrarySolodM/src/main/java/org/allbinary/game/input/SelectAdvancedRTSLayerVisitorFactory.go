// 
// AllBinary Open License Version 1 
// Copyright (c) 2006 AllBinary 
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
// jpackage org.allbinary.game.input

// jclass SelectAdvancedRTSLayerVisitorFactory extends Object implements SelectRTSLayerVisitorFactoryInterface
var SelectAdvancedRTSLayerVisitorFactory__sinit int64 = 0
var SelectAdvancedRTSLayerVisitorFactory__sv_instance int64 = 0
func SelectAdvancedRTSLayerVisitorFactory__sget_instance() int64 {
    SelectAdvancedRTSLayerVisitorFactory__clinit()
    return SelectAdvancedRTSLayerVisitorFactory__sv_instance
    return 0
}
func SelectAdvancedRTSLayerVisitorFactory__sset_instance(v int64) int64 {
    SelectAdvancedRTSLayerVisitorFactory__clinit()
    SelectAdvancedRTSLayerVisitorFactory__sv_instance = v
    return v
    return 0
}
func SelectAdvancedRTSLayerVisitorFactory__clinit() int64 {
    if (SelectAdvancedRTSLayerVisitorFactory__sinit != 0) {
        return 0
    }
    SelectAdvancedRTSLayerVisitorFactory__sinit = 1
    Object__clinit()
    SelectAdvancedRTSLayerVisitorFactory__sv_instance = SelectAdvancedRTSLayerVisitorFactory__new_0()
    return 0
    return 0
}
func SelectAdvancedRTSLayerVisitorFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func SelectAdvancedRTSLayerVisitorFactory__s_getInstance_0() int64 {
    SelectAdvancedRTSLayerVisitorFactory__clinit()
        return SelectAdvancedRTSLayerVisitorFactory__sget_instance()
    return 0
    return 0
}
func SelectAdvancedRTSLayerVisitorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SelectAdvancedRTSLayerVisitorFactory__initFields(this)
    return 0
    return 0
}
func SelectAdvancedRTSLayerVisitorFactory__new_0() int64 {
    SelectAdvancedRTSLayerVisitorFactory__clinit()
    var this int64 = jnew(jcid_SelectAdvancedRTSLayerVisitorFactory, jsize_SelectAdvancedRTSLayerVisitorFactory)
    _ = this
    SelectAdvancedRTSLayerVisitorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SelectAdvancedRTSLayerVisitorFactory__m_create_1__pO(this int64, p_selectedRTSLayersPlayerGameInput int64) int64 {
    var l_selectedRTSLayersPlayerGameInput int64 = p_selectedRTSLayersPlayerGameInput
    _ = l_selectedRTSLayersPlayerGameInput
        return SelectAdvancedRTSLayerVisitor__new_1(l_selectedRTSLayersPlayerGameInput)
    return 0
    return 0
}

