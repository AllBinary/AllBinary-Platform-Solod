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

// jclass SelectAdvancedRTSLayerVisitor extends Visitor
// jfield SelectAdvancedRTSLayerVisitor selectedRTSLayersPlayerGameInput
var SelectAdvancedRTSLayerVisitor__sinit int64 = 0
func SelectAdvancedRTSLayerVisitor__clinit() int64 {
    if (SelectAdvancedRTSLayerVisitor__sinit != 0) {
        return 0
    }
    SelectAdvancedRTSLayerVisitor__sinit = 1
    Visitor__clinit()
    return 0
    return 0
}
func SelectAdvancedRTSLayerVisitor__initFields(this int64) int64 {
    return 0
    return 0
}
func SelectAdvancedRTSLayerVisitor__init_1(this int64, p_selectedRTSLayersPlayerGameInput int64) int64 {
    var l_selectedRTSLayersPlayerGameInput int64 = p_selectedRTSLayersPlayerGameInput
    _ = l_selectedRTSLayersPlayerGameInput
    Visitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SelectAdvancedRTSLayerVisitor__initFields(this)
        SelectAdvancedRTSLayerVisitor__uset_selectedRTSLayersPlayerGameInput(this, l_selectedRTSLayersPlayerGameInput)
    return 0
    return 0
}
func SelectAdvancedRTSLayerVisitor__new_1(p_selectedRTSLayersPlayerGameInput int64) int64 {
    SelectAdvancedRTSLayerVisitor__clinit()
    var this int64 = jnew(jcid_SelectAdvancedRTSLayerVisitor, jsize_SelectAdvancedRTSLayerVisitor)
    _ = this
    SelectAdvancedRTSLayerVisitor__init_1(this, p_selectedRTSLayersPlayerGameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SelectAdvancedRTSLayerVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        var l_selectedLayer int64 = l_anyType
        _ = l_selectedLayer
        if jt(jb(jt(jb(l_selectedLayer != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) && jt(jb(jm_getType_0(l_selectedLayer) == BuildingLayer__s_getStaticType_0())))) {
            var l_rtsGameLayer int64 = l_selectedLayer
            _ = l_rtsGameLayer
            var l_assignWaypointsUtil int64 = AssignWaypointsUtil__s_getInstance_0()
            _ = l_assignWaypointsUtil
            if (jexc != 0) {
    return 0
    }
            var l_list int64 = jm_getSelectedBasicArrayList_0(SelectAdvancedRTSLayerVisitor__uget_selectedRTSLayersPlayerGameInput(this))
            _ = l_list
            if (jexc != 0) {
    return 0
    }
            var l_currentRTSLayer int64 = 0
            _ = l_currentRTSLayer
            var l_unitLayer int64 = 0
            _ = l_unitLayer
            {
                var l_index int64 = ji(jm_size_0(l_list) - 1)
            _ = l_index
                var jfirst_N78922 bool = true
_ = jfirst_N78922
                for {
                    if (!jfirst_N78922) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N78922 = false
                    if (!jt(jb(l_index >= 0))) {
                        break
                    }
                l_currentRTSLayer = jm_get_1__hI(l_list, l_index)
                if (jexc != 0) {
    break
    }
                if jt(jb(jm_getType_0(l_currentRTSLayer) == UnitLayer__s_getStaticType_0())) {
                    l_unitLayer = l_currentRTSLayer
                    jm_setParentLayer_1__hO__xAdvancedRTSGameLayer(l_unitLayer, l_rtsGameLayer)
                    if (jexc != 0) {
    break
    }
                    jm_set_2__hOO__xUnitLayer_AdvancedRTSGameLayer(l_assignWaypointsUtil, l_unitLayer, l_rtsGameLayer)
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}

