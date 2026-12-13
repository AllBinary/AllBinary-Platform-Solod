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
// jpackage org.allbinary.game.resource

// jclass ResourceRelativeRelationshipFactory extends Object implements ResourceRelativeRelationshipFactoryInterface
// jfield ResourceRelativeRelationshipFactory basicArrayListUtil hashtable initialized
var ResourceRelativeRelationshipFactory__sinit int64 = 0
func ResourceRelativeRelationshipFactory__clinit() int64 {
    if (ResourceRelativeRelationshipFactory__sinit != 0) {
        return 0
    }
    ResourceRelativeRelationshipFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ResourceRelativeRelationshipFactory__initFields(this int64) int64 {
    ResourceRelativeRelationshipFactory__uset_basicArrayListUtil(this, BasicArrayListUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ResourceRelativeRelationshipFactory__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ResourceRelativeRelationshipFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ResourceRelativeRelationshipFactory__initFields(this)
    return 0
}
func ResourceRelativeRelationshipFactory__new_0() int64 {
    ResourceRelativeRelationshipFactory__clinit()
    var this int64 = jnew(jcid_ResourceRelativeRelationshipFactory, jsize_ResourceRelativeRelationshipFactory)
    _ = this
    ResourceRelativeRelationshipFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ResourceRelativeRelationshipFactory__m_init_1__pI(this int64, p_level int64) int64 {
    var l_level int64 = p_level
    _ = l_level
        jm_setInitialized_1__hZ(this, 1)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ResourceRelativeRelationshipFactory__m_getResourceRelativeRelationshipList_1__pS(this int64, p_resource int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
        var l_listCanBeNull int64 = jm_get_1__hS(ResourceRelativeRelationshipFactory__uget_hashtable(this), l_resource)
        _ = l_listCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_listCanBeNull == 0)) {
            return jm_getImmutableInstance_0(ResourceRelativeRelationshipFactory__uget_basicArrayListUtil(this))
        }
        return l_listCanBeNull
    return 0
    return 0
}
func ResourceRelativeRelationshipFactory__m_addResourceRelativeRelationship_2__pSO(this int64, p_resource int64, p_hardPoint int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
    var l_hardPoint int64 = p_hardPoint
    _ = l_hardPoint
        var l_list int64 = jm_getResourceRelativeRelationshipList_1__hS(this, l_resource)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_list == jm_getImmutableInstance_0(ResourceRelativeRelationshipFactory__uget_basicArrayListUtil(this)))) {
            l_list = BasicArrayListD__new_0()
            if (jexc != 0) {
    return 0
    }
        }
        jm_add_1__hO__xRelativeRelationship(l_list, l_hardPoint)
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hSO__xString_BasicArrayList(ResourceRelativeRelationshipFactory__uget_hashtable(this), l_resource, l_list)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ResourceRelativeRelationshipFactory__m_isLoadingLevel_1__pI(this int64, p_level int64) int64 {
    var l_level int64 = p_level
    _ = l_level
        return 0
    return 0
    return 0
}
func ResourceRelativeRelationshipFactory__m_isFeature_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func ResourceRelativeRelationshipFactory__m_setInitialized_1__pZ(this int64, p_initialized int64) int64 {
    var l_initialized int64 = p_initialized
    _ = l_initialized
        ResourceRelativeRelationshipFactory__uset_initialized(this, l_initialized)
    return 0
    return 0
}
func ResourceRelativeRelationshipFactory__m_isInitialized_0(this int64) int64 {
        return ResourceRelativeRelationshipFactory__uget_initialized(this)
    return 0
    return 0
}

