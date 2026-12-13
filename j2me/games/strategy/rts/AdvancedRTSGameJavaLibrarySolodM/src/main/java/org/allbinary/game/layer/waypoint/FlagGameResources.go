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
// jpackage org.allbinary.game.layer.waypoint

// jclass FlagGameResources extends BasicGameResources
// jfield FlagGameResources NAME RESOURCE_ICON_ANIMATION RESOURCE_ICON_BUILD RESOURCE_ICON ICON_SIZE
var FlagGameResources__sinit int64 = 0
var FlagGameResources__sv_ICON int64 = 0
func FlagGameResources__sget_ICON() int64 {
    FlagGameResources__clinit()
    return FlagGameResources__sv_ICON
    return 0
}
func FlagGameResources__sset_ICON(v int64) int64 {
    FlagGameResources__clinit()
    FlagGameResources__sv_ICON = v
    return v
    return 0
}
var FlagGameResources__sv_BUILD int64 = 0
func FlagGameResources__sget_BUILD() int64 {
    FlagGameResources__clinit()
    return FlagGameResources__sv_BUILD
    return 0
}
func FlagGameResources__sset_BUILD(v int64) int64 {
    FlagGameResources__clinit()
    FlagGameResources__sv_BUILD = v
    return v
    return 0
}
var FlagGameResources__sv_DESTROY int64 = 0
func FlagGameResources__sget_DESTROY() int64 {
    FlagGameResources__clinit()
    return FlagGameResources__sv_DESTROY
    return 0
}
func FlagGameResources__sset_DESTROY(v int64) int64 {
    FlagGameResources__clinit()
    FlagGameResources__sv_DESTROY = v
    return v
    return 0
}
var FlagGameResources__sv_ICON_BUILD int64 = 0
func FlagGameResources__sget_ICON_BUILD() int64 {
    FlagGameResources__clinit()
    return FlagGameResources__sv_ICON_BUILD
    return 0
}
func FlagGameResources__sset_ICON_BUILD(v int64) int64 {
    FlagGameResources__clinit()
    FlagGameResources__sv_ICON_BUILD = v
    return v
    return 0
}
func FlagGameResources__clinit() int64 {
    if (FlagGameResources__sinit != 0) {
        return 0
    }
    FlagGameResources__sinit = 1
    BasicGameResources__clinit()
    FlagGameResources__sv_ICON = jr_literal(&jls_f489a30cf3bc, "_icon")
    FlagGameResources__sv_BUILD = jr_literal(&jls_9845a68bbd3c, "_build")
    FlagGameResources__sv_DESTROY = jr_literal(&jls_1620606a01fb, "_destroy")
    FlagGameResources__sv_ICON_BUILD = jr_concat(jr_literal(&jls_f489a30cf3bc, "_icon"), FlagGameResources__sget_BUILD())
    return 0
    return 0
}
func FlagGameResources__initFields(this int64) int64 {
    FlagGameResources__uset_NAME(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    FlagGameResources__uset_RESOURCE_ICON_ANIMATION(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    FlagGameResources__uset_RESOURCE_ICON_BUILD(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    FlagGameResources__uset_RESOURCE_ICON(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    FlagGameResources__uset_ICON_SIZE(this, jr_literal(&jls_88ec3a1b0c37, "_64_by_64.png"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func FlagGameResources__init_0(this int64) int64 {
    BasicGameResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FlagGameResources__initFields(this)
    return 0
    return 0
}
func FlagGameResources__new_0() int64 {
    FlagGameResources__clinit()
    var this int64 = jnew(jcid_FlagGameResources, jsize_FlagGameResources)
    _ = this
    FlagGameResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FlagGameResources__m_append_2__pSS(this int64, p_ROOT int64, p_sizeString int64) int64 {
    var l_ROOT int64 = p_ROOT
    _ = l_ROOT
    var l_sizeString int64 = p_sizeString
    _ = l_sizeString
        BasicGameResources__m_append_2__hSS(this, l_ROOT, l_sizeString)
        if (jexc != 0) {
    return 0
    }
        var l_string int64 = jm_getName_0(GameGraphicsResourceUtil__s_getInstance_0())
        _ = l_string
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(BasicGameResources__sget_stringBuffer(), 0, jm_length_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_ROOT)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), FlagGameResources__sget_DESTROY())
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_string)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_sizeString)
        if (jexc != 0) {
    return 0
    }
        FlagGameResources__uset_RESOURCE_DESTROY(this, jm_toString_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(BasicGameResources__sget_stringBuffer(), 0, jm_length_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), FlagGameResources__sget_ICON())
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_ROOT)
        if (jexc != 0) {
    return 0
    }
        FlagGameResources__uset_RESOURCE_ICON_ANIMATION(this, jm_toString_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(BasicGameResources__sget_stringBuffer(), 0, jm_length_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_ROOT)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), FlagGameResources__sget_ICON())
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_string)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), FlagGameResources__uget_ICON_SIZE(this))
        if (jexc != 0) {
    return 0
    }
        FlagGameResources__uset_RESOURCE_ICON(this, jm_toString_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(BasicGameResources__sget_stringBuffer(), 0, jm_length_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_ROOT)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), FlagGameResources__sget_ICON_BUILD())
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_string)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), FlagGameResources__uget_ICON_SIZE(this))
        if (jexc != 0) {
    return 0
    }
        FlagGameResources__uset_RESOURCE_ICON_BUILD(this, jm_toString_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_f489a30cf3bc int64 = 0
var jls_9845a68bbd3c int64 = 0
var jls_1620606a01fb int64 = 0
var jls_88ec3a1b0c37 int64 = 0

