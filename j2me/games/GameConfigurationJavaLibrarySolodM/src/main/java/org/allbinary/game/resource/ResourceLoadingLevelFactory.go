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

// jclass ResourceLoadingLevelFactory extends Object
// jfield ResourceLoadingLevelFactory LOAD_EARLY LOAD_TOUCH LOAD_GAME LEVEL MAX_LEVEL LOAD_ALL RESOURCE_LOADING_LEVEL_ARRAY
var ResourceLoadingLevelFactory__sinit int64 = 0
var ResourceLoadingLevelFactory__sv_instance int64 = 0
func ResourceLoadingLevelFactory__sget_instance() int64 {
    ResourceLoadingLevelFactory__clinit()
    return ResourceLoadingLevelFactory__sv_instance
    return 0
}
func ResourceLoadingLevelFactory__sset_instance(v int64) int64 {
    ResourceLoadingLevelFactory__clinit()
    ResourceLoadingLevelFactory__sv_instance = v
    return v
    return 0
}
func ResourceLoadingLevelFactory__clinit() int64 {
    if (ResourceLoadingLevelFactory__sinit != 0) {
        return 0
    }
    ResourceLoadingLevelFactory__sinit = 1
    Object__clinit()
    ResourceLoadingLevelFactory__sv_instance = ResourceLoadingLevelFactory__new_0()
    return 0
    return 0
}
func ResourceLoadingLevelFactory__initFields(this int64) int64 {
    ResourceLoadingLevelFactory__uset_LOAD_EARLY(this, ResourceLoadingLevel__new_2(jr_literal(&jls_2566b42c3e2a, "Load Early"), Integer__sget_MAX_VALUE()))
    if (jexc != 0) {
        return 0
    }
    ResourceLoadingLevelFactory__uset_LOAD_TOUCH(this, ResourceLoadingLevel__new_2(jr_literal(&jls_e73c67747c25, "Load Touch"), ji(Integer__sget_MAX_VALUE() - 1)))
    if (jexc != 0) {
        return 0
    }
    ResourceLoadingLevelFactory__uset_LOAD_GAME(this, ResourceLoadingLevel__new_2(jr_literal(&jls_3d4196533ad7, "Load Game"), ji(Integer__sget_MAX_VALUE() - 2)))
    if (jexc != 0) {
        return 0
    }
    ResourceLoadingLevelFactory__uset_LEVEL(this, ResourceLoadingLevel__new_2(jr_literal(&jls_5468f93f232b, "Level"), ji(Integer__sget_MAX_VALUE() - 99)))
    if (jexc != 0) {
        return 0
    }
    ResourceLoadingLevelFactory__uset_MAX_LEVEL(this, ResourceLoadingLevel__new_2(jr_literal(&jls_95200d613f1d, "Max Level"), ji(Integer__sget_MAX_VALUE() - 100)))
    if (jexc != 0) {
        return 0
    }
    ResourceLoadingLevelFactory__uset_LOAD_ALL(this, ResourceLoadingLevel__new_2(jr_literal(&jls_be5230a58be5, "Load All"), (-1)))
    if (jexc != 0) {
        return 0
    }
    ResourceLoadingLevelFactory__uset_RESOURCE_LOADING_LEVEL_ARRAY(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(6), 0, ResourceLoadingLevelFactory__uget_LOAD_ALL(this)), 1, ResourceLoadingLevelFactory__uget_MAX_LEVEL(this)), 2, ResourceLoadingLevelFactory__uget_LEVEL(this)), 3, ResourceLoadingLevelFactory__uget_LOAD_GAME(this)), 4, ResourceLoadingLevelFactory__uget_LOAD_TOUCH(this)), 5, ResourceLoadingLevelFactory__uget_LOAD_EARLY(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ResourceLoadingLevelFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ResourceLoadingLevelFactory__initFields(this)
    return 0
}
func ResourceLoadingLevelFactory__new_0() int64 {
    ResourceLoadingLevelFactory__clinit()
    var this int64 = jnew(jcid_ResourceLoadingLevelFactory, jsize_ResourceLoadingLevelFactory)
    _ = this
    ResourceLoadingLevelFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ResourceLoadingLevelFactory__s_getInstance_0() int64 {
    ResourceLoadingLevelFactory__clinit()
        return ResourceLoadingLevelFactory__sget_instance()
    return 0
    return 0
}
func ResourceLoadingLevelFactory__m_getLevelString_1__pI(this int64, p_level int64) int64 {
    var l_level int64 = p_level
    _ = l_level
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66737 bool = true
_ = jfirst_N66737
            for {
                if (!jfirst_N66737) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66737 = false
                if (!jt(jb(l_index < jr_alen(ResourceLoadingLevelFactory__uget_RESOURCE_LOADING_LEVEL_ARRAY(this))))) {
                    break
                }
            if jt(jb(l_level == jm_getLevel_0(jr_aget(ResourceLoadingLevelFactory__uget_RESOURCE_LOADING_LEVEL_ARRAY(this), l_index)))) {
                return jm_getName_0(jr_aget(ResourceLoadingLevelFactory__uget_RESOURCE_LOADING_LEVEL_ARRAY(this), l_index))
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jr_strOfLong(l_level)
    return 0
    return 0
}
var jls_2566b42c3e2a int64 = 0
var jls_e73c67747c25 int64 = 0
var jls_3d4196533ad7 int64 = 0
var jls_5468f93f232b int64 = 0
var jls_95200d613f1d int64 = 0
var jls_be5230a58be5 int64 = 0

