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
// jpackage org.allbinary.game.configuration.feature

// jclass InGameFeatureChoiceGroups extends Object
// jfield InGameFeatureChoiceGroups hashtable
var InGameFeatureChoiceGroups__sinit int64 = 0
var InGameFeatureChoiceGroups__sv_gameFeatureChoiceGroupsExclusive int64 = 0
func InGameFeatureChoiceGroups__sget_gameFeatureChoiceGroupsExclusive() int64 {
    InGameFeatureChoiceGroups__clinit()
    return InGameFeatureChoiceGroups__sv_gameFeatureChoiceGroupsExclusive
    return 0
}
func InGameFeatureChoiceGroups__sset_gameFeatureChoiceGroupsExclusive(v int64) int64 {
    InGameFeatureChoiceGroups__clinit()
    InGameFeatureChoiceGroups__sv_gameFeatureChoiceGroupsExclusive = v
    return v
    return 0
}
var InGameFeatureChoiceGroups__sv_gameFeatureChoiceGroupsMultiple int64 = 0
func InGameFeatureChoiceGroups__sget_gameFeatureChoiceGroupsMultiple() int64 {
    InGameFeatureChoiceGroups__clinit()
    return InGameFeatureChoiceGroups__sv_gameFeatureChoiceGroupsMultiple
    return 0
}
func InGameFeatureChoiceGroups__sset_gameFeatureChoiceGroupsMultiple(v int64) int64 {
    InGameFeatureChoiceGroups__clinit()
    InGameFeatureChoiceGroups__sv_gameFeatureChoiceGroupsMultiple = v
    return v
    return 0
}
func InGameFeatureChoiceGroups__clinit() int64 {
    if (InGameFeatureChoiceGroups__sinit != 0) {
        return 0
    }
    InGameFeatureChoiceGroups__sinit = 1
    Object__clinit()
    InGameFeatureChoiceGroups__sv_gameFeatureChoiceGroupsExclusive = InGameFeatureChoiceGroups__new_0()
    InGameFeatureChoiceGroups__sv_gameFeatureChoiceGroupsMultiple = InGameFeatureChoiceGroups__new_0()
    return 0
    return 0
}
func InGameFeatureChoiceGroups__initFields(this int64) int64 {
    InGameFeatureChoiceGroups__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func InGameFeatureChoiceGroups__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    InGameFeatureChoiceGroups__initFields(this)
    return 0
    return 0
}
func InGameFeatureChoiceGroups__new_0() int64 {
    InGameFeatureChoiceGroups__clinit()
    var this int64 = jnew(jcid_InGameFeatureChoiceGroups, jsize_InGameFeatureChoiceGroups)
    _ = this
    InGameFeatureChoiceGroups__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InGameFeatureChoiceGroups__s_getExclusiveInstance_0() int64 {
    InGameFeatureChoiceGroups__clinit()
        return InGameFeatureChoiceGroups__sget_gameFeatureChoiceGroupsExclusive()
    return 0
    return 0
}
func InGameFeatureChoiceGroups__s_getMultipleInstance_0() int64 {
    InGameFeatureChoiceGroups__clinit()
        return InGameFeatureChoiceGroups__sget_gameFeatureChoiceGroupsMultiple()
    return 0
    return 0
}
func InGameFeatureChoiceGroups__m_get_0(this int64) int64 {
        return InGameFeatureChoiceGroups__uget_hashtable(this)
    return 0
    return 0
}
func InGameFeatureChoiceGroups__m_add_2__pSO(this int64, p_name int64, p_list int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_list int64 = p_list
    _ = l_list
        jm_put_2__hSO__xString_BasicArrayList(InGameFeatureChoiceGroups__uget_hashtable(this), l_name, l_list)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

