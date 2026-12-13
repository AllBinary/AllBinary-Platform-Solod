// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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

// jclass SelectRTSLayerVisitorFactory extends Object implements SelectRTSLayerVisitorFactoryInterface
var SelectRTSLayerVisitorFactory__sinit int64 = 0
var SelectRTSLayerVisitorFactory__sv_instance int64 = 0
func SelectRTSLayerVisitorFactory__sget_instance() int64 {
    SelectRTSLayerVisitorFactory__clinit()
    return SelectRTSLayerVisitorFactory__sv_instance
    return 0
}
func SelectRTSLayerVisitorFactory__sset_instance(v int64) int64 {
    SelectRTSLayerVisitorFactory__clinit()
    SelectRTSLayerVisitorFactory__sv_instance = v
    return v
    return 0
}
func SelectRTSLayerVisitorFactory__clinit() int64 {
    if (SelectRTSLayerVisitorFactory__sinit != 0) {
        return 0
    }
    SelectRTSLayerVisitorFactory__sinit = 1
    Object__clinit()
    SelectRTSLayerVisitorFactory__sv_instance = SelectRTSLayerVisitorFactory__new_0()
    return 0
    return 0
}
func SelectRTSLayerVisitorFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func SelectRTSLayerVisitorFactory__s_getInstance_0() int64 {
    SelectRTSLayerVisitorFactory__clinit()
        return SelectRTSLayerVisitorFactory__sget_instance()
    return 0
    return 0
}
func SelectRTSLayerVisitorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SelectRTSLayerVisitorFactory__initFields(this)
    return 0
    return 0
}
func SelectRTSLayerVisitorFactory__new_0() int64 {
    SelectRTSLayerVisitorFactory__clinit()
    var this int64 = jnew(jcid_SelectRTSLayerVisitorFactory, jsize_SelectRTSLayerVisitorFactory)
    _ = this
    SelectRTSLayerVisitorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SelectRTSLayerVisitorFactory__m_create_1__pO(this int64, p_selectedRTSLayersPlayerGameInput int64) int64 {
    var l_selectedRTSLayersPlayerGameInput int64 = p_selectedRTSLayersPlayerGameInput
    _ = l_selectedRTSLayersPlayerGameInput
        return SelectRTSLayerVisitor__new_0()
    return 0
    return 0
}

