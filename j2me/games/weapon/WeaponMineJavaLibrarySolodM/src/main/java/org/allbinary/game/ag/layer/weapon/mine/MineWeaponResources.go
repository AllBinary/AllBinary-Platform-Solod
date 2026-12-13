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
// jpackage org.allbinary.game.ag.layer.weapon.mine

// jclass MineWeaponResources extends BasicGameResources
// jfield MineWeaponResources DROP_TEXT_RESOURCE DROP_RESOURCE DROP_ICON_RESOURCE
var MineWeaponResources__sinit int64 = 0
var MineWeaponResources__sv_instance int64 = 0
func MineWeaponResources__sget_instance() int64 {
    MineWeaponResources__clinit()
    return MineWeaponResources__sv_instance
    return 0
}
func MineWeaponResources__sset_instance(v int64) int64 {
    MineWeaponResources__clinit()
    MineWeaponResources__sv_instance = v
    return v
    return 0
}
func MineWeaponResources__clinit() int64 {
    if (MineWeaponResources__sinit != 0) {
        return 0
    }
    MineWeaponResources__sinit = 1
    BasicGameResources__clinit()
    MineWeaponResources__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func MineWeaponResources__initFields(this int64) int64 {
    MineWeaponResources__uset_DROP_TEXT_RESOURCE(this, jr_literal(&jls_f678fabf02dd, "/mine_drop_text_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    MineWeaponResources__uset_DROP_RESOURCE(this, jr_literal(&jls_c3bd6eb9b479, "/mine_drop_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    MineWeaponResources__uset_DROP_ICON_RESOURCE(this, jr_literal(&jls_148402f77995, "/mine_drop_icon_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MineWeaponResources__s_getInstance_0() int64 {
    MineWeaponResources__clinit()
        if jt(jb(MineWeaponResources__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            MineWeaponResources__sset_instance(MineWeaponResources__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return MineWeaponResources__sget_instance()
    return 0
    return 0
}
func MineWeaponResources__init_0(this int64) int64 {
    BasicGameResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MineWeaponResources__initFields(this)
        var l_ROOT int64 = jr_literal(&jls_906388283b2d, "/mine")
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
func MineWeaponResources__new_0() int64 {
    MineWeaponResources__clinit()
    var this int64 = jnew(jcid_MineWeaponResources, jsize_MineWeaponResources)
    _ = this
    MineWeaponResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_f678fabf02dd int64 = 0
var jls_c3bd6eb9b479 int64 = 0
var jls_148402f77995 int64 = 0
var jls_906388283b2d int64 = 0
var jls_a8f590caaefd int64 = 0

