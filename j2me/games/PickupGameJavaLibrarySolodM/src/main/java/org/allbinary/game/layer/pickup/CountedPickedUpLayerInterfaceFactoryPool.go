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
// jpackage org.allbinary.game.layer.pickup

// jclass CountedPickedUpLayerInterfaceFactoryPool extends Object
// jfield CountedPickedUpLayerInterfaceFactoryPool list
var CountedPickedUpLayerInterfaceFactoryPool__sinit int64 = 0
var CountedPickedUpLayerInterfaceFactoryPool__sv_SINGLETON int64 = 0
func CountedPickedUpLayerInterfaceFactoryPool__sget_SINGLETON() int64 {
    CountedPickedUpLayerInterfaceFactoryPool__clinit()
    return CountedPickedUpLayerInterfaceFactoryPool__sv_SINGLETON
    return 0
}
func CountedPickedUpLayerInterfaceFactoryPool__sset_SINGLETON(v int64) int64 {
    CountedPickedUpLayerInterfaceFactoryPool__clinit()
    CountedPickedUpLayerInterfaceFactoryPool__sv_SINGLETON = v
    return v
    return 0
}
func CountedPickedUpLayerInterfaceFactoryPool__clinit() int64 {
    if (CountedPickedUpLayerInterfaceFactoryPool__sinit != 0) {
        return 0
    }
    CountedPickedUpLayerInterfaceFactoryPool__sinit = 1
    Object__clinit()
    CountedPickedUpLayerInterfaceFactoryPool__sv_SINGLETON = CountedPickedUpLayerInterfaceFactoryPool__new_0()
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactoryPool__initFields(this int64) int64 {
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactoryPool__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CountedPickedUpLayerInterfaceFactoryPool__initFields(this)
        CountedPickedUpLayerInterfaceFactoryPool__uset_list(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactoryPool__new_0() int64 {
    CountedPickedUpLayerInterfaceFactoryPool__clinit()
    var this int64 = jnew(jcid_CountedPickedUpLayerInterfaceFactoryPool, jsize_CountedPickedUpLayerInterfaceFactoryPool)
    _ = this
    CountedPickedUpLayerInterfaceFactoryPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CountedPickedUpLayerInterfaceFactoryPool__m_getList_0(this int64) int64 {
        return CountedPickedUpLayerInterfaceFactoryPool__uget_list(this)
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactoryPool__s_getInstance_0() int64 {
    CountedPickedUpLayerInterfaceFactoryPool__clinit()
        return CountedPickedUpLayerInterfaceFactoryPool__sget_SINGLETON()
    return 0
    return 0
}
func CountedPickedUpLayerInterfaceFactoryPool__s_init_0() int64 {
    CountedPickedUpLayerInterfaceFactoryPool__clinit()
        CountedPickedUpLayerInterfaceFactoryPool__sset_SINGLETON(CountedPickedUpLayerInterfaceFactoryPool__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

