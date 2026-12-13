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
// jpackage org.allbinary.game.input.form

// jclass CompositeRTSFormInput extends RTSFormInput
// jfield CompositeRTSFormInput rtsFormInputArray itemIndex isPrimaryWaypointCreator
var CompositeRTSFormInput__sinit int64 = 0
func CompositeRTSFormInput__clinit() int64 {
    if (CompositeRTSFormInput__sinit != 0) {
        return 0
    }
    CompositeRTSFormInput__sinit = 1
    RTSFormInput__clinit()
    return 0
    return 0
}
func CompositeRTSFormInput__initFields(this int64) int64 {
    return 0
    return 0
}
func CompositeRTSFormInput__init_3(this int64, p_groupInterface int64, p_isPrimaryWaypointCreator int64, p_itemIndex int64) int64 {
    var l_groupInterface int64 = p_groupInterface
    _ = l_groupInterface
    var l_isPrimaryWaypointCreator int64 = p_isPrimaryWaypointCreator
    _ = l_isPrimaryWaypointCreator
    var l_itemIndex int64 = p_itemIndex
    _ = l_itemIndex
        RTSFormInput__init_1(this, l_groupInterface)
        if (jexc != 0) {
    return 0
    }
        CompositeRTSFormInput__initFields(this)
        CompositeRTSFormInput__uset_itemIndex(this, l_itemIndex)
        CompositeRTSFormInput__uset_isPrimaryWaypointCreator(this, l_isPrimaryWaypointCreator)
        CompositeRTSFormInput__uset_rtsFormInputArray(this, jr_newArray(2))
        if (jexc != 0) {
    return 0
    }
        jr_aset(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0, WaypointRTSFormInput__new_2(CompositeRTSFormInput__uget_groupInterfaceArray(this), l_isPrimaryWaypointCreator))
        if (jexc != 0) {
    return 0
    }
        jr_aset(CompositeRTSFormInput__uget_rtsFormInputArray(this), 1, UnitRTSFormInput__new_1(CompositeRTSFormInput__uget_groupInterfaceArray(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CompositeRTSFormInput__new_3(p_groupInterface int64, p_isPrimaryWaypointCreator int64, p_itemIndex int64) int64 {
    CompositeRTSFormInput__clinit()
    var this int64 = jnew(jcid_CompositeRTSFormInput, jsize_CompositeRTSFormInput)
    _ = this
    CompositeRTSFormInput__init_3(this, p_groupInterface, p_isPrimaryWaypointCreator, p_itemIndex)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CompositeRTSFormInput__m_setAllBinaryGameLayerManager_1__pO(this int64, p_allBinaryGameLayerManager int64) int64 {
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
        RTSFormInput__m_setAllBinaryGameLayerManager_1__hO__xAllBinaryGameLayerManager(this, l_allBinaryGameLayerManager)
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCompositeInterface int64 = l_allBinaryGameLayerManager
        _ = l_geographicMapCompositeInterface
        var l_geographicMapInterface int64 = jr_aget(jm_getGeographicMapInterface_0(l_geographicMapCompositeInterface), 0)
        _ = l_geographicMapInterface
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(CompositeRTSFormInput__uget_rtsFormInputArray(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N81676 bool = true
_ = jfirst_N81676
            for {
                if (!jfirst_N81676) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N81676 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_setAllBinaryGameLayerManager_1__hO__xAllBinaryGameLayerManager(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), l_index), l_allBinaryGameLayerManager)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CompositeRTSFormInput__m_processAtPoint_4__pOOOO(this int64, p_associatedRtsLayer int64, p_rtsPlayerLayerInterface int64, p_layerManager int64, p_point int64) int64 {
    var l_associatedRtsLayer int64 = p_associatedRtsLayer
    _ = l_associatedRtsLayer
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_point int64 = p_point
    _ = l_point
        var l_scrollSelectionForm int64 = jm_getCurrentScrollSelectionForm_0(l_rtsPlayerLayerInterface)
        _ = l_scrollSelectionForm
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = jm_getSelectedIndexForPoint_1__hO__xGPoint(l_scrollSelectionForm, l_point)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jm_isStickyItemSelected_0(this)) && jt(jb(l_associatedRtsLayer == CollidableDestroyableDamageableLayer__s_getNullInstance_0())))) {
            if jt(jb(jm_getSelectedStickyItemIndex_0(this) <= jr_aget(CompositeRTSFormInput__uget_itemIndex(this), 0))) {
                jm_processAtPoint_4__hOOOO__xCollidableDestroyableDamageableLayer_RTSPlayerLayerInterface_AllBinaryLayerManager_GPoint(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0), l_associatedRtsLayer, l_rtsPlayerLayerInterface, l_layerManager, l_point)
                if (jexc != 0) {
    return 0
    }
            }
        } else if jt(jb(l_index > jr_aget(CompositeRTSFormInput__uget_itemIndex(this), 0))) {
            jm_processAtPoint_4__hOOOO__xCollidableDestroyableDamageableLayer_RTSPlayerLayerInterface_AllBinaryLayerManager_GPoint(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 1), l_associatedRtsLayer, l_rtsPlayerLayerInterface, l_layerManager, l_point)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CompositeRTSFormInput__m_processGameSpecific_5__pOOOOI(this int64, p_associatedRtsLayer int64, p_rtsPlayerLayerInterface int64, p_layerManager int64, p_item int64, p_index int64) int64 {
    var l_associatedRtsLayer int64 = p_associatedRtsLayer
    _ = l_associatedRtsLayer
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_item int64 = p_item
    _ = l_item
    var l_index int64 = p_index
    _ = l_index
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(CompositeRTSFormInput__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jgetf_INDEX_LABEL(CommonLabels__s_getInstance_0()), jr_strOfLong(l_index)), jr_literal(&jls_0b37d87af13b, " > ")), jr_strOfLong(jr_aget(CompositeRTSFormInput__uget_itemIndex(this), 0))), this, jgetf_PROCESS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jm_isStickyItemSelected_0(this)) && jt(jb(l_associatedRtsLayer == CollidableDestroyableDamageableLayer__s_getNullInstance_0())))) {
            if jt(jb(jm_getSelectedStickyItemIndex_0(this) <= jr_aget(CompositeRTSFormInput__uget_itemIndex(this), 0))) {
                jm_processGameSpecific_5__hOOOOI__xCollidableDestroyableDamageableLayer_RTSPlayerLayerInterface_AllBinaryLayerManager_ABCustomItem_int(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0), l_associatedRtsLayer, l_rtsPlayerLayerInterface, l_layerManager, l_item, l_index)
                if (jexc != 0) {
    return 0
    }
            }
        } else if jt(jb(l_index > jr_aget(CompositeRTSFormInput__uget_itemIndex(this), 0))) {
            jm_processGameSpecific_5__hOOOOI__xCollidableDestroyableDamageableLayer_RTSPlayerLayerInterface_AllBinaryLayerManager_ABCustomItem_int(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 1), l_associatedRtsLayer, l_rtsPlayerLayerInterface, l_layerManager, l_item, l_index)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CompositeRTSFormInput__m_processSticky_4__pOOOO(this int64, p_associatedRtsLayer int64, p_rtsPlayerLayerInterface int64, p_layerManager int64, p_point int64) int64 {
    var l_associatedRtsLayer int64 = p_associatedRtsLayer
    _ = l_associatedRtsLayer
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_point int64 = p_point
    _ = l_point
        return jm_processSticky_4__hOOOO__xCollidableDestroyableDamageableLayer_RTSPlayerLayerInterface_AllBinaryLayerManager_GPoint(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0), l_associatedRtsLayer, l_rtsPlayerLayerInterface, l_layerManager, l_point)
    return 0
    return 0
}
func CompositeRTSFormInput__m_processStickyGameSpecific_5__pOOOOI(this int64, p_associatedRtsLayer int64, p_rtsPlayerLayerInterface int64, p_layerManager int64, p_item int64, p_index int64) int64 {
    var l_associatedRtsLayer int64 = p_associatedRtsLayer
    _ = l_associatedRtsLayer
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_item int64 = p_item
    _ = l_item
    var l_index int64 = p_index
    _ = l_index
        jm_processStickyGameSpecific_5__hOOOOI__xCollidableDestroyableDamageableLayer_RTSPlayerLayerInterface_AllBinaryLayerManager_ABCustomItem_int(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0), l_associatedRtsLayer, l_rtsPlayerLayerInterface, l_layerManager, l_item, l_index)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CompositeRTSFormInput__m_getSelectedStickyItemIndex_0(this int64) int64 {
        return jm_getSelectedStickyItemIndex_0(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0))
    return 0
    return 0
}
func CompositeRTSFormInput__m_isStickyItemSelected_0(this int64) int64 {
        return jm_isStickyItemSelected_0(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0))
    return 0
    return 0
}
func CompositeRTSFormInput__m_setStickyItemSelected_1__pZ(this int64, p_stickyItemSelected int64) int64 {
    var l_stickyItemSelected int64 = p_stickyItemSelected
    _ = l_stickyItemSelected
        jm_setStickyItemSelected_1__hZ(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0), l_stickyItemSelected)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CompositeRTSFormInput__m_getSelectedStickyItem_0(this int64) int64 {
        return jm_getSelectedStickyItem_0(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0))
    return 0
    return 0
}
func CompositeRTSFormInput__m_setSelectedStickyItem_1__pO(this int64, p_selectedStickyItem int64) int64 {
    var l_selectedStickyItem int64 = p_selectedStickyItem
    _ = l_selectedStickyItem
        jm_setSelectedStickyItem_1__hO__xABCustomItem(jr_aget(CompositeRTSFormInput__uget_rtsFormInputArray(this), 0), l_selectedStickyItem)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_0b37d87af13b int64 = 0

