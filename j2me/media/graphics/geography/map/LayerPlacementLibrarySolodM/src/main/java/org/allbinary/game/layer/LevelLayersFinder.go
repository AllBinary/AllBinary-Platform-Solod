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
// jpackage org.allbinary.game.layer

// jclass LevelLayersFinder extends Object
// jfield LevelLayersFinder enumerationUtil
var LevelLayersFinder__sinit int64 = 0
var LevelLayersFinder__sv_instance int64 = 0
func LevelLayersFinder__sget_instance() int64 {
    LevelLayersFinder__clinit()
    return LevelLayersFinder__sv_instance
    return 0
}
func LevelLayersFinder__sset_instance(v int64) int64 {
    LevelLayersFinder__clinit()
    LevelLayersFinder__sv_instance = v
    return v
    return 0
}
func LevelLayersFinder__clinit() int64 {
    if (LevelLayersFinder__sinit != 0) {
        return 0
    }
    LevelLayersFinder__sinit = 1
    Object__clinit()
    LevelLayersFinder__sv_instance = LevelLayersFinder__new_0()
    return 0
    return 0
}
func LevelLayersFinder__initFields(this int64) int64 {
    LevelLayersFinder__uset_enumerationUtil(this, EnumerationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LevelLayersFinder__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LevelLayersFinder__initFields(this)
    return 0
}
func LevelLayersFinder__new_0() int64 {
    LevelLayersFinder__clinit()
    var this int64 = jnew(jcid_LevelLayersFinder, jsize_LevelLayersFinder)
    _ = this
    LevelLayersFinder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LevelLayersFinder__s_getInstance_0() int64 {
    LevelLayersFinder__clinit()
        return LevelLayersFinder__sget_instance()
    return 0
    return 0
}
func LevelLayersFinder__m_get_1__pO(this int64, p_hashtable int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
        var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
        _ = l_smallIntegerSingletonFactory
        if (jexc != 0) {
    return 0
    }
        var l_list int64 = BasicArrayListD__new_0()
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_enumeration int64 = jm_keys_0(l_hashtable)
        _ = l_enumeration
        if (jexc != 0) {
    return 0
    }
        var l_layerHashtableCanBeNull int64 = 0
        _ = l_layerHashtableCanBeNull
        var l_integerCanBeNull int64 = 0
        _ = l_integerCanBeNull
        var l_cachedIntegerCanBeNull int64 = 0
        _ = l_cachedIntegerCanBeNull
        for jt(jm_hasMoreElements_1__hO__xEnumeration(LevelLayersFinder__uget_enumerationUtil(this), l_enumeration)) {
            l_layerHashtableCanBeNull = jm_get_1__hO__xAny(l_hashtable, jm_nextElement_1__hO__xEnumeration(LevelLayersFinder__uget_enumerationUtil(this), l_enumeration))
            if (jexc != 0) {
    break
    }
            l_integerCanBeNull = jm_get_1__hO__xAny(l_layerHashtableCanBeNull, Layer__sget_ID())
            if (jexc != 0) {
    break
    }
            l_cachedIntegerCanBeNull = jm_getAt_1__hI(l_smallIntegerSingletonFactory, jm_intValue_0(l_integerCanBeNull))
            if (jexc != 0) {
    break
    }
            if jt(jnot(jm_contains_1__hO__xInteger(l_list, l_cachedIntegerCanBeNull))) {
                jm_add_1__hO__xInteger(l_list, l_cachedIntegerCanBeNull)
                if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_list
    return 0
    return 0
}

