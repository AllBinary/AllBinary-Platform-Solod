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
// jpackage org.allbinary.game.ai

// jclass ArtificialIntelligenceInterfaceFactoryInterfaceFactory extends Object
// jfield ArtificialIntelligenceInterfaceFactoryInterfaceFactory list
var ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sinit int64 = 0
var ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sv_SINGLETON int64 = 0
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sget_SINGLETON() int64 {
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__clinit()
    return ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sv_SINGLETON
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sset_SINGLETON(v int64) int64 {
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__clinit()
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sv_SINGLETON = v
    return v
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__clinit() int64 {
    if (ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sinit != 0) {
        return 0
    }
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sinit = 1
    Object__clinit()
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sv_SINGLETON = ArtificialIntelligenceInterfaceFactoryInterfaceFactory__new_0()
    return 0
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__initFields(this int64) int64 {
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__uset_list(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ArtificialIntelligenceInterfaceFactoryInterfaceFactory__initFields(this)
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__new_0() int64 {
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__clinit()
    var this int64 = jnew(jcid_ArtificialIntelligenceInterfaceFactoryInterfaceFactory, jsize_ArtificialIntelligenceInterfaceFactoryInterfaceFactory)
    _ = this
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__m_clear_0(this int64) int64 {
        ArtificialIntelligenceInterfaceFactoryInterfaceFactory__uset_list(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__s_getInstance_0() int64 {
    ArtificialIntelligenceInterfaceFactoryInterfaceFactory__clinit()
        return ArtificialIntelligenceInterfaceFactoryInterfaceFactory__sget_SINGLETON()
    return 0
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__m_getInstanceFromCollection_1__pO(this int64, p_hashtable int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
        var l_typeInteger int64 = jm_get_1__hO__xAny(l_hashtable, BasicAI__sget_ID())
        _ = l_typeInteger
        if (jexc != 0) {
    return 0
    }
        var l_type int64 = jm_intValue_0(l_typeInteger)
        _ = l_type
        if (jexc != 0) {
    return 0
    }
        var l_artificialIntelligenceInterfaceFactoryInterface int64 = jr_aget(jgetf_objectArray(ArtificialIntelligenceInterfaceFactoryInterfaceFactory__uget_list(this)), ji(l_type - 1))
        _ = l_artificialIntelligenceInterfaceFactoryInterface
        if (jexc != 0) {
    return 0
    }
        return l_artificialIntelligenceInterfaceFactoryInterface
    return 0
    return 0
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory__m_add_1__pO(this int64, p_artificialIntelligenceInterfaceFactoryInterface int64) int64 {
    var l_artificialIntelligenceInterfaceFactoryInterface int64 = p_artificialIntelligenceInterfaceFactoryInterface
    _ = l_artificialIntelligenceInterfaceFactoryInterface
        jm_add_1__hO__xArtificialIntelligenceInterfaceFactoryInterface(ArtificialIntelligenceInterfaceFactoryInterfaceFactory__uget_list(this), l_artificialIntelligenceInterfaceFactoryInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

