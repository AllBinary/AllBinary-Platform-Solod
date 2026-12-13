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
// jpackage org.allbinary.game.input.form

// jclass RTSFormInput extends Object
// jfield RTSFormInput logUtil groupCommonFactory hashtable newUnconstructedRTSLayerInterfaceArray groupInterfaceArray selectedGeographicCellPosition stickyItemSelected selectedStickyItemIndex selectedStickyItem
var RTSFormInput__sinit int64 = 0
func RTSFormInput__clinit() int64 {
    if (RTSFormInput__sinit != 0) {
        return 0
    }
    RTSFormInput__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func RTSFormInput__initFields(this int64) int64 {
    RTSFormInput__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RTSFormInput__uset_groupCommonFactory(this, GroupCommonFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RTSFormInput__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    RTSFormInput__uset_newUnconstructedRTSLayerInterfaceArray(this, jr_newArray(7))
    if (jexc != 0) {
        return 0
    }
    RTSFormInput__uset_selectedGeographicCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    RTSFormInput__uset_selectedStickyItem(this, ABCustomItem__s_getNullInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RTSFormInput__init_1(this int64, p_groupInterfaceArray int64) int64 {
    var l_groupInterfaceArray int64 = p_groupInterfaceArray
    _ = l_groupInterfaceArray
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RTSFormInput__initFields(this)
        var l_size int64 = jr_alen(RTSFormInput__uget_newUnconstructedRTSLayerInterfaceArray(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N83598 bool = true
_ = jfirst_N83598
            for {
                if (!jfirst_N83598) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N83598 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_aset(RTSFormInput__uget_newUnconstructedRTSLayerInterfaceArray(this), l_index, CollidableDestroyableDamageableLayer__s_getNullInstance_0())
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        RTSFormInput__uset_groupInterfaceArray(this, l_groupInterfaceArray)
        jm_put_2__hSU(RTSFormInput__uget_hashtable(this), jgetf_NAME(DirectionFactory__s_getInstance_0()), jgetf_DOWN(DirectionFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_groupInterfaceArray != 0)) {
            jm_put_2__hUA(RTSFormInput__uget_hashtable(this), jgetf_ID(RTSFormInput__uget_groupCommonFactory(this)), l_groupInterfaceArray)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func RTSFormInput__new_1(p_groupInterfaceArray int64) int64 {
    RTSFormInput__clinit()
    var this int64 = jnew(jcid_RTSFormInput, jsize_RTSFormInput)
    _ = this
    RTSFormInput__init_1(this, p_groupInterfaceArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSFormInput__m_setAllBinaryGameLayerManager_1__pO(this int64, p_allBinaryGameLayerManager int64) int64 {
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
    return 0
    return 0
}
func RTSFormInput__m_processAtPoint_4__pOOOO(this int64, p_associatedRtsLayer int64, p_rtsPlayerLayerInterface int64, p_layerManager int64, p_point int64) int64 {
    var l_associatedRtsLayer int64 = p_associatedRtsLayer
    _ = l_associatedRtsLayer
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_point int64 = p_point
    _ = l_point
        var l_index int64 = jm_getIndexAt_2__hOO__xRTSPlayerLayerInterface_GPoint(this, l_rtsPlayerLayerInterface, l_point)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index < 0)) {
            return 0
        }
        var l_scrollSelectionForm int64 = jm_getCurrentScrollSelectionForm_0(l_rtsPlayerLayerInterface)
        _ = l_scrollSelectionForm
        if (jexc != 0) {
    return 0
    }
        var l_item int64 = jm_get_1__hI(l_scrollSelectionForm, l_index)
        _ = l_item
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_item == 0)) {
            return 0
        }
        jm_processGameSpecific_5__hOOOOI__xCollidableDestroyableDamageableLayer_RTSPlayerLayerInterface_AllBinaryLayerManager_ABCustomItem_int(this, l_associatedRtsLayer, l_rtsPlayerLayerInterface, l_layerManager, l_item, l_index)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSFormInput__m_process_1__pO(this int64, p_layerManager int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
        jm_setAllBinaryGameLayerManager_1__hO__xAllBinaryGameLayerManager(this, l_layerManager)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSFormInput__m_processGameSpecific_5__pOOOOI(this int64, p_associatedRtsLayer int64, p_rtsPlayerLayerInterface int64, p_layerManager int64, p_item int64, p_index int64) int64 {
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
    return 0
    return 0
}
func RTSFormInput__m_processSticky_4__pOOOO(this int64, p_associatedRtsLayer int64, p_rtsPlayerLayerInterface int64, p_layerManager int64, p_point int64) int64 {
    var l_associatedRtsLayer int64 = p_associatedRtsLayer
    _ = l_associatedRtsLayer
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_point int64 = p_point
    _ = l_point
        var l_index int64 = jm_getIndexAt_2__hOO__xRTSPlayerLayerInterface_GPoint(this, l_rtsPlayerLayerInterface, l_point)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index < 0)) {
            return 0
        }
        var l_scrollSelectionForm int64 = jm_getCurrentScrollSelectionForm_0(l_rtsPlayerLayerInterface)
        _ = l_scrollSelectionForm
        if (jexc != 0) {
    return 0
    }
        var l_item int64 = jm_get_1__hI(l_scrollSelectionForm, l_index)
        _ = l_item
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_item == 0)) {
            return 0
        }
        jm_processStickyGameSpecific_5__hOOOOI__xCollidableDestroyableDamageableLayer_RTSPlayerLayerInterface_AllBinaryLayerManager_ABCustomItem_int(this, l_associatedRtsLayer, l_rtsPlayerLayerInterface, l_layerManager, l_item, l_index)
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func RTSFormInput__m_processStickyGameSpecific_5__pOOOOI(this int64, p_associatedRtsLayer int64, p_rtsPlayerLayerInterface int64, p_layerManager int64, p_item int64, p_index int64) int64 {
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
    return 0
    return 0
}
func RTSFormInput__m_getItemAt_2__pOO(this int64, p_rtsPlayerLayerInterface int64, p_point int64) int64 {
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_point int64 = p_point
    _ = l_point
        jm_putF_3__hSOS(RTSFormInput__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_dbcde796461e, "Point: ")), jm_toString_1__hO__xGPoint(StringUtil__s_getInstance_0(), l_point))), this, jr_literal(&jls_1ba9cc30dfd6, "getItemAt"))
        if (jexc != 0) {
    return 0
    }
        var l_scrollSelectionForm int64 = jm_getCurrentScrollSelectionForm_0(l_rtsPlayerLayerInterface)
        _ = l_scrollSelectionForm
        if (jexc != 0) {
    return 0
    }
        return jm_getSelectedItem_1__hO__xGPoint(l_scrollSelectionForm, l_point)
    return 0
    return 0
}
func RTSFormInput__m_getIndexAt_2__pOO(this int64, p_rtsPlayerLayerInterface int64, p_point int64) int64 {
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_point int64 = p_point
    _ = l_point
        jm_putF_3__hSOS(RTSFormInput__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_dbcde796461e, "Point: ")), jm_toString_1__hO__xGPoint(StringUtil__s_getInstance_0(), l_point))), this, jr_literal(&jls_1ba9cc30dfd6, "getItemAt"))
        if (jexc != 0) {
    return 0
    }
        var l_scrollSelectionForm int64 = jm_getCurrentScrollSelectionForm_0(l_rtsPlayerLayerInterface)
        _ = l_scrollSelectionForm
        if (jexc != 0) {
    return 0
    }
        return jm_getSelectedIndexForPoint_1__hO__xGPoint(l_scrollSelectionForm, l_point)
    return 0
    return 0
}
func RTSFormInput__m_getInstance_3__pOOO(this int64, p_layerManager int64, p_aItem int64, p_geographicMapCellPosition int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_aItem int64 = p_aItem
    _ = l_aItem
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_item int64 = l_aItem
        _ = l_item
        var l_layerInterfaceFactoryInterface int64 = jm_getLayerInterfaceFactoryInterface_0(l_item)
        _ = l_layerInterfaceFactoryInterface
        if (jexc != 0) {
    return 0
    }
        var l_cellPoint int64 = jm_getPoint_0(l_geographicMapCellPosition)
        _ = l_cellPoint
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_layerInterfaceFactoryInterface != 0)) {
            jm_put_2__hUO(RTSFormInput__uget_hashtable(this), AllBinaryGameLayerManager__sget_ID(), l_layerManager)
            if (jexc != 0) {
    return 0
    }
            return jm_getNextInstance_4__hOIII(l_layerInterfaceFactoryInterface, jm_getHashtable_0(this), jm_getX_0(l_cellPoint), jm_getY_0(l_cellPoint), jm_getZ_0(l_cellPoint))
        }
        return CollidableDestroyableDamageableLayer__s_getNullInstance_0()
    return 0
    return 0
}
func RTSFormInput__m_getSelectedGeographicCellPosition_0(this int64) int64 {
        return RTSFormInput__uget_selectedGeographicCellPosition(this)
    return 0
    return 0
}
func RTSFormInput__m_setSelectedGeographicCellPosition_1__pO(this int64, p_selectedGeographicCellPosition int64) int64 {
    var l_selectedGeographicCellPosition int64 = p_selectedGeographicCellPosition
    _ = l_selectedGeographicCellPosition
        jm_putF_3__hSOS(RTSFormInput__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_93b290a6250f, "Selected GeographicMapCellPosition: ")), jm_toString_0(l_selectedGeographicCellPosition))), this, jr_literal(&jls_ea5fe7fd1a9c, "setSelectedGeographicCellPosition"))
        if (jexc != 0) {
    return 0
    }
        RTSFormInput__uset_selectedGeographicCellPosition(this, l_selectedGeographicCellPosition)
    return 0
    return 0
}
func RTSFormInput__m_isStickyItemSelected_0(this int64) int64 {
        return RTSFormInput__uget_stickyItemSelected(this)
    return 0
    return 0
}
func RTSFormInput__m_setStickyItemSelected_1__pZ(this int64, p_stickyItemSelected int64) int64 {
    var l_stickyItemSelected int64 = p_stickyItemSelected
    _ = l_stickyItemSelected
        RTSFormInput__uset_stickyItemSelected(this, l_stickyItemSelected)
    return 0
    return 0
}
func RTSFormInput__m_getSelectedStickyItem_0(this int64) int64 {
        return RTSFormInput__uget_selectedStickyItem(this)
    return 0
    return 0
}
func RTSFormInput__m_setSelectedStickyItem_1__pO(this int64, p_selectedStickyItem int64) int64 {
    var l_selectedStickyItem int64 = p_selectedStickyItem
    _ = l_selectedStickyItem
        RTSFormInput__uset_selectedStickyItem(this, l_selectedStickyItem)
    return 0
    return 0
}
func RTSFormInput__m_getSelectedStickyItemIndex_0(this int64) int64 {
        return RTSFormInput__uget_selectedStickyItemIndex(this)
    return 0
    return 0
}
func RTSFormInput__m_setSelectedStickyItemIndex_1__pI(this int64, p_selectedStickyItemIndex int64) int64 {
    var l_selectedStickyItemIndex int64 = p_selectedStickyItemIndex
    _ = l_selectedStickyItemIndex
        RTSFormInput__uset_selectedStickyItemIndex(this, l_selectedStickyItemIndex)
    return 0
    return 0
}
func RTSFormInput__m_getHashtable_0(this int64) int64 {
        return RTSFormInput__uget_hashtable(this)
    return 0
    return 0
}
var jls_dbcde796461e int64 = 0
var jls_1ba9cc30dfd6 int64 = 0
var jls_93b290a6250f int64 = 0
var jls_ea5fe7fd1a9c int64 = 0

