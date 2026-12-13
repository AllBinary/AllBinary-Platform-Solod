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
// jpackage org.allbinary.game.tracking

// jclass TrackingEvent extends AllBinaryEventObject
// jfield TrackingEvent layerInterface
var TrackingEvent__sinit int64 = 0
func TrackingEvent__clinit() int64 {
    if (TrackingEvent__sinit != 0) {
        return 0
    }
    TrackingEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func TrackingEvent__initFields(this int64) int64 {
    TrackingEvent__uset_layerInterface(this, AllBinaryLayer__sget_NULL_ALLBINARY_LAYER())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TrackingEvent__init_1(this int64, p_allBinaryLayerInterface int64) int64 {
    var l_allBinaryLayerInterface int64 = p_allBinaryLayerInterface
    _ = l_allBinaryLayerInterface
        AllBinaryEventObject__init_1(this, l_allBinaryLayerInterface)
        if (jexc != 0) {
    return 0
    }
        TrackingEvent__initFields(this)
        if jt(jb(l_allBinaryLayerInterface != TrackingEventHandler__s_getInstance_0())) {
            jm_setLayerInterface_1__hO__xAllBinaryLayer(this, l_allBinaryLayerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func TrackingEvent__new_1(p_allBinaryLayerInterface int64) int64 {
    TrackingEvent__clinit()
    var this int64 = jnew(jcid_TrackingEvent, jsize_TrackingEvent)
    _ = this
    TrackingEvent__init_1(this, p_allBinaryLayerInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TrackingEvent__m_init_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_setSource_1__hO__xAny(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TrackingEvent__m_getLayerInterface_0(this int64) int64 {
        return TrackingEvent__uget_layerInterface(this)
    return 0
    return 0
}
func TrackingEvent__m_setLayerInterface_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        TrackingEvent__uset_layerInterface(this, l_layerInterface)
    return 0
    return 0
}
func TrackingEvent__m_setLayerInterfaceForCircularStaticPool_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        TrackingEvent__uset_layerInterface(this, l_layerInterface)
    return 0
    return 0
}
func TrackingEvent__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_24530da7a8be, "TrackingEvent: \x0a"))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c448ece3600b, "LayerInterface: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(TrackingEvent__uget_layerInterface(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_24530da7a8be int64 = 0
var jls_c448ece3600b int64 = 0

