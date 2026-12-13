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
// jpackage org.allbinary.game.layer

// jclass AdvancedRTSLayerFormFactory extends RTSLayerFormFactory
// jfield AdvancedRTSLayerFormFactory logUtil scrollSelectionForm
var AdvancedRTSLayerFormFactory__sinit int64 = 0
func AdvancedRTSLayerFormFactory__clinit() int64 {
    if (AdvancedRTSLayerFormFactory__sinit != 0) {
        return 0
    }
    AdvancedRTSLayerFormFactory__sinit = 1
    RTSLayerFormFactory__clinit()
    return 0
    return 0
}
func AdvancedRTSLayerFormFactory__initFields(this int64) int64 {
    AdvancedRTSLayerFormFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AdvancedRTSLayerFormFactory__init_2(this int64, p_label int64, p_itemArrayFactoryInterface int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_itemArrayFactoryInterface int64 = p_itemArrayFactoryInterface
    _ = l_itemArrayFactoryInterface
    RTSLayerFormFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AdvancedRTSLayerFormFactory__initFields(this)
        var l_scrollSelectionForm int64 = ScrollSelectionForm__s_getNullScrollSelectionForm_0()
        _ = l_scrollSelectionForm
        if (jexc != 0) {
    return 0
    }
        for {
            var l_items int64 = jm_getItems_0(l_itemArrayFactoryInterface)
            _ = l_items
            if (jexc != 0) {
    break
    }
            l_scrollSelectionForm = RTSScrollSelectionFormFactory__s_getInstance_2__hSA(l_label, l_items)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(AdvancedRTSLayerFormFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        AdvancedRTSLayerFormFactory__uset_scrollSelectionForm(this, l_scrollSelectionForm)
    return 0
    return 0
}
func AdvancedRTSLayerFormFactory__new_2(p_label int64, p_itemArrayFactoryInterface int64) int64 {
    AdvancedRTSLayerFormFactory__clinit()
    var this int64 = jnew(jcid_AdvancedRTSLayerFormFactory, jsize_AdvancedRTSLayerFormFactory)
    _ = this
    AdvancedRTSLayerFormFactory__init_2(this, p_label, p_itemArrayFactoryInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AdvancedRTSLayerFormFactory__m_getInstance_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        return AdvancedRTSLayerFormFactory__uget_scrollSelectionForm(this)
    return 0
    return 0
}

