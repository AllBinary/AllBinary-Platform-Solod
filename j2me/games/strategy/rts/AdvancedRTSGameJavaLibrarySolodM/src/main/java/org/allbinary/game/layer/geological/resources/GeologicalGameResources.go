// 
// AllBinary Open License Version 1 
// Copyright (c) 2002 AllBinary 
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
// jpackage org.allbinary.game.layer.geological.resources

// jclass GeologicalGameResources extends BasicGameResources
var GeologicalGameResources__sinit int64 = 0
var GeologicalGameResources__sv_instance int64 = 0
func GeologicalGameResources__sget_instance() int64 {
    GeologicalGameResources__clinit()
    return GeologicalGameResources__sv_instance
    return 0
}
func GeologicalGameResources__sset_instance(v int64) int64 {
    GeologicalGameResources__clinit()
    GeologicalGameResources__sv_instance = v
    return v
    return 0
}
func GeologicalGameResources__clinit() int64 {
    if (GeologicalGameResources__sinit != 0) {
        return 0
    }
    GeologicalGameResources__sinit = 1
    BasicGameResources__clinit()
    GeologicalGameResources__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func GeologicalGameResources__initFields(this int64) int64 {
    return 0
    return 0
}
func GeologicalGameResources__s_getInstance_0() int64 {
    GeologicalGameResources__clinit()
        if jt(jb(GeologicalGameResources__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            GeologicalGameResources__sset_instance(GeologicalGameResources__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return GeologicalGameResources__sget_instance()
    return 0
    return 0
}
func GeologicalGameResources__init_0(this int64) int64 {
    BasicGameResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GeologicalGameResources__initFields(this)
        var l_ROOT int64 = jr_literal(&jls_609212817e46, "/resource")
        _ = l_ROOT
        var l_SMALL int64 = jr_literal(&jls_a8f590caaefd, "_20_by_20.png")
        _ = l_SMALL
        var l_MEDIUM int64 = l_SMALL
        _ = l_MEDIUM
        var l_SIZE_FOUR int64 = l_SMALL
        _ = l_SIZE_FOUR
        var l_SIZE_FIVE int64 = l_SMALL
        _ = l_SIZE_FIVE
        var l_SIZE_SIX int64 = l_SMALL
        _ = l_SIZE_SIX
        var l_SIZE int64 = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(5), 0, l_SMALL), 1, l_MEDIUM), 2, l_SIZE_FOUR), 3, l_SIZE_FIVE), 4, l_SIZE_SIX)
        _ = l_SIZE
        BasicGameResources__m_init_2__hSA(this, l_ROOT, l_SIZE)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeologicalGameResources__new_0() int64 {
    GeologicalGameResources__clinit()
    var this int64 = jnew(jcid_GeologicalGameResources, jsize_GeologicalGameResources)
    _ = this
    GeologicalGameResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeologicalGameResources__m_append_2__pSS(this int64, p_ROOT int64, p_sizeString int64) int64 {
    var l_ROOT int64 = p_ROOT
    _ = l_ROOT
    var l_sizeString int64 = p_sizeString
    _ = l_sizeString
        BasicGameResources__m_append_2__hSS(this, l_ROOT, l_sizeString)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeologicalGameResources__m_getString_0(this int64) int64 {
        if jt(AndroidUtil__s_isAndroid_0()) {
            return jm_getStringForFeature_1__hU(GameGraphicsResourceUtil__s_getInstance_0(), jgetf_SPRITE_QUARTER_ROTATION_GRAPHICS(GraphicsFeatureFactory__s_getInstance_0()))
        } else {
            return BasicGameResources__m_getString_0(this)
        }
    return 0
    return 0
}
var jls_609212817e46 int64 = 0
var jls_a8f590caaefd int64 = 0

