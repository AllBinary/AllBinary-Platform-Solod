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
// jpackage org.allbinary.game.ag.layer.pickup.life

// jclass LifeResources extends Object
// jfield LifeResources RESOURCE
var LifeResources__sinit int64 = 0
var LifeResources__sv_SINGLETON int64 = 0
func LifeResources__sget_SINGLETON() int64 {
    LifeResources__clinit()
    return LifeResources__sv_SINGLETON
    return 0
}
func LifeResources__sset_SINGLETON(v int64) int64 {
    LifeResources__clinit()
    LifeResources__sv_SINGLETON = v
    return v
    return 0
}
func LifeResources__clinit() int64 {
    if (LifeResources__sinit != 0) {
        return 0
    }
    LifeResources__sinit = 1
    Object__clinit()
    LifeResources__sv_SINGLETON = LifeResources__new_0()
    return 0
    return 0
}
func LifeResources__initFields(this int64) int64 {
    LifeResources__uset_RESOURCE(this, jr_literal(&jls_68fa58882799, "life_drop_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LifeResources__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LifeResources__initFields(this)
    return 0
    return 0
}
func LifeResources__new_0() int64 {
    LifeResources__clinit()
    var this int64 = jnew(jcid_LifeResources, jsize_LifeResources)
    _ = this
    LifeResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LifeResources__s_getInstance_0() int64 {
    LifeResources__clinit()
        return LifeResources__sget_SINGLETON()
    return 0
    return 0
}
var jls_68fa58882799 int64 = 0

