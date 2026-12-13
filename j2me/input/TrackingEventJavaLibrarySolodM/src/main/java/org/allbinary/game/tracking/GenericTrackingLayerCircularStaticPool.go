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

// jclass GenericTrackingLayerCircularStaticPool extends AllBinaryLayerCircularPool
var GenericTrackingLayerCircularStaticPool__sinit int64 = 0
var GenericTrackingLayerCircularStaticPool__sv_SINGLETON int64 = 0
func GenericTrackingLayerCircularStaticPool__sget_SINGLETON() int64 {
    GenericTrackingLayerCircularStaticPool__clinit()
    return GenericTrackingLayerCircularStaticPool__sv_SINGLETON
    return 0
}
func GenericTrackingLayerCircularStaticPool__sset_SINGLETON(v int64) int64 {
    GenericTrackingLayerCircularStaticPool__clinit()
    GenericTrackingLayerCircularStaticPool__sv_SINGLETON = v
    return v
    return 0
}
func GenericTrackingLayerCircularStaticPool__clinit() int64 {
    if (GenericTrackingLayerCircularStaticPool__sinit != 0) {
        return 0
    }
    GenericTrackingLayerCircularStaticPool__sinit = 1
    AllBinaryLayerCircularPool__clinit()
    GenericTrackingLayerCircularStaticPool__sv_SINGLETON = GenericTrackingLayerCircularStaticPool__new_0()
    return 0
    return 0
}
func GenericTrackingLayerCircularStaticPool__initFields(this int64) int64 {
    return 0
    return 0
}
func GenericTrackingLayerCircularStaticPool__init_0(this int64) int64 {
    AllBinaryLayerCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GenericTrackingLayerCircularStaticPool__initFields(this)
    return 0
    return 0
}
func GenericTrackingLayerCircularStaticPool__new_0() int64 {
    GenericTrackingLayerCircularStaticPool__clinit()
    var this int64 = jnew(jcid_GenericTrackingLayerCircularStaticPool, jsize_GenericTrackingLayerCircularStaticPool)
    _ = this
    GenericTrackingLayerCircularStaticPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GenericTrackingLayerCircularStaticPool__s_getInstance_0() int64 {
    GenericTrackingLayerCircularStaticPool__clinit()
        return GenericTrackingLayerCircularStaticPool__sget_SINGLETON()
    return 0
    return 0
}

