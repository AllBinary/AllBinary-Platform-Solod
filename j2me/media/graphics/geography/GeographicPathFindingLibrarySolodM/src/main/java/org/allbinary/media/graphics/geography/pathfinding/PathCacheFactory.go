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
// jpackage org.allbinary.media.graphics.geography.pathfinding

// jclass PathCacheFactory extends Object
// jfield PathCacheFactory basicArrayListUtil hashtable
var PathCacheFactory__sinit int64 = 0
var PathCacheFactory__sv_pathFactory int64 = 0
func PathCacheFactory__sget_pathFactory() int64 {
    PathCacheFactory__clinit()
    return PathCacheFactory__sv_pathFactory
    return 0
}
func PathCacheFactory__sset_pathFactory(v int64) int64 {
    PathCacheFactory__clinit()
    PathCacheFactory__sv_pathFactory = v
    return v
    return 0
}
func PathCacheFactory__clinit() int64 {
    if (PathCacheFactory__sinit != 0) {
        return 0
    }
    PathCacheFactory__sinit = 1
    Object__clinit()
    PathCacheFactory__sv_pathFactory = PathCacheFactory__new_0()
    return 0
    return 0
}
func PathCacheFactory__initFields(this int64) int64 {
    PathCacheFactory__uset_basicArrayListUtil(this, BasicArrayListUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PathCacheFactory__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PathCacheFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PathCacheFactory__initFields(this)
    return 0
    return 0
}
func PathCacheFactory__new_0() int64 {
    PathCacheFactory__clinit()
    var this int64 = jnew(jcid_PathCacheFactory, jsize_PathCacheFactory)
    _ = this
    PathCacheFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathCacheFactory__s_getInstance_0() int64 {
    PathCacheFactory__clinit()
        return PathCacheFactory__sget_pathFactory()
    return 0
    return 0
}
func PathCacheFactory__m_getSize_0(this int64) int64 {
        return jm_size_0(PathCacheFactory__uget_hashtable(this))
    return 0
    return 0
}
func PathCacheFactory__m_add_2__pOO(this int64, p_pathId int64, p_list int64) int64 {
    var l_pathId int64 = p_pathId
    _ = l_pathId
    var l_list int64 = p_list
    _ = l_list
        jm_put_2__hOO__xInteger_BasicArrayList(PathCacheFactory__uget_hashtable(this), l_pathId, l_list)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathCacheFactory__m_remove_1__pO(this int64, p_pathId int64) int64 {
    var l_pathId int64 = p_pathId
    _ = l_pathId
        jm_remove_1__hO__xInteger(PathCacheFactory__uget_hashtable(this), l_pathId)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathCacheFactory__m_removeAll_0(this int64) int64 {
        jm_clear_0(PathCacheFactory__uget_hashtable(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(PathCacheFactory__uget_hashtable(this)) > 0)) {
            jthrow(Exception__new_1(jr_literal(&jls_7480b9232ebd, "Did not clear")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func PathCacheFactory__m_getOrCreate_1__pO(this int64, p_pathIdInteger int64) int64 {
    var l_pathIdInteger int64 = p_pathIdInteger
    _ = l_pathIdInteger
        var l_listCanBeNull int64 = jm_get_1__hO__xInteger(PathCacheFactory__uget_hashtable(this), l_pathIdInteger)
        _ = l_listCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_listCanBeNull == 0)) {
            l_listCanBeNull = jm_getImmutableInstance_0(PathCacheFactory__uget_basicArrayListUtil(this))
            if (jexc != 0) {
    return 0
    }
        }
        return l_listCanBeNull
    return 0
    return 0
}
var jls_7480b9232ebd int64 = 0

