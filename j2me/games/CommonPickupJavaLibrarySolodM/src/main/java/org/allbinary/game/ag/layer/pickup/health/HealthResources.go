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
// jpackage org.allbinary.game.ag.layer.pickup.health

// jclass HealthResources extends Object
// jfield HealthResources RESOURCE
var HealthResources__sinit int64 = 0
var HealthResources__sv_SINGLETON int64 = 0
func HealthResources__sget_SINGLETON() int64 {
    HealthResources__clinit()
    return HealthResources__sv_SINGLETON
    return 0
}
func HealthResources__sset_SINGLETON(v int64) int64 {
    HealthResources__clinit()
    HealthResources__sv_SINGLETON = v
    return v
    return 0
}
func HealthResources__clinit() int64 {
    if (HealthResources__sinit != 0) {
        return 0
    }
    HealthResources__sinit = 1
    Object__clinit()
    HealthResources__sv_SINGLETON = HealthResources__new_0()
    return 0
    return 0
}
func HealthResources__initFields(this int64) int64 {
    HealthResources__uset_RESOURCE(this, jr_literal(&jls_b138c20a5e90, "health_drop_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HealthResources__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HealthResources__initFields(this)
    return 0
    return 0
}
func HealthResources__new_0() int64 {
    HealthResources__clinit()
    var this int64 = jnew(jcid_HealthResources, jsize_HealthResources)
    _ = this
    HealthResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HealthResources__s_getInstance_0() int64 {
    HealthResources__clinit()
        return HealthResources__sget_SINGLETON()
    return 0
    return 0
}
var jls_b138c20a5e90 int64 = 0

