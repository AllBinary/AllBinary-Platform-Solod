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
// jpackage org.allbinary.game.ag.layer.pickup.points

// jclass PointsResources extends Object
// jfield PointsResources RESOURCE RESOURCE_2 RESOURCE_3 RESOURCE_4
var PointsResources__sinit int64 = 0
var PointsResources__sv_SINGLETON int64 = 0
func PointsResources__sget_SINGLETON() int64 {
    PointsResources__clinit()
    return PointsResources__sv_SINGLETON
    return 0
}
func PointsResources__sset_SINGLETON(v int64) int64 {
    PointsResources__clinit()
    PointsResources__sv_SINGLETON = v
    return v
    return 0
}
func PointsResources__clinit() int64 {
    if (PointsResources__sinit != 0) {
        return 0
    }
    PointsResources__sinit = 1
    Object__clinit()
    PointsResources__sv_SINGLETON = PointsResources__new_0()
    return 0
    return 0
}
func PointsResources__initFields(this int64) int64 {
    PointsResources__uset_RESOURCE(this, jr_literal(&jls_f80e53d71157, "points_drop_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    PointsResources__uset_RESOURCE_2(this, jr_literal(&jls_177659f671d0, "points_2_drop_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    PointsResources__uset_RESOURCE_3(this, jr_literal(&jls_ec44458d5e9a, "points_3_drop_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    PointsResources__uset_RESOURCE_4(this, jr_literal(&jls_ad0494a9a19d, "points_4_drop_20_by_20.png"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PointsResources__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PointsResources__initFields(this)
    return 0
    return 0
}
func PointsResources__new_0() int64 {
    PointsResources__clinit()
    var this int64 = jnew(jcid_PointsResources, jsize_PointsResources)
    _ = this
    PointsResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PointsResources__s_getInstance_0() int64 {
    PointsResources__clinit()
        return PointsResources__sget_SINGLETON()
    return 0
    return 0
}
var jls_f80e53d71157 int64 = 0
var jls_177659f671d0 int64 = 0
var jls_ec44458d5e9a int64 = 0
var jls_ad0494a9a19d int64 = 0

