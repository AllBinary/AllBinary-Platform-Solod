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
// jpackage org.allbinary.game.layer.pickup

// jclass PickedUpLayerTypeFactory extends Object
// jfield PickedUpLayerTypeFactory NONE BEAM MINE PROJECTILE ENHANCEMENT MORPH PART HEAL LIFE POINTS
var PickedUpLayerTypeFactory__sinit int64 = 0
var PickedUpLayerTypeFactory__sv_instance int64 = 0
func PickedUpLayerTypeFactory__sget_instance() int64 {
    PickedUpLayerTypeFactory__clinit()
    return PickedUpLayerTypeFactory__sv_instance
    return 0
}
func PickedUpLayerTypeFactory__sset_instance(v int64) int64 {
    PickedUpLayerTypeFactory__clinit()
    PickedUpLayerTypeFactory__sv_instance = v
    return v
    return 0
}
func PickedUpLayerTypeFactory__clinit() int64 {
    if (PickedUpLayerTypeFactory__sinit != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__sinit = 1
    Object__clinit()
    PickedUpLayerTypeFactory__sv_instance = PickedUpLayerTypeFactory__new_0()
    return 0
    return 0
}
func PickedUpLayerTypeFactory__initFields(this int64) int64 {
    PickedUpLayerTypeFactory__uset_NONE(this, PickedUpLayerType__new_1(jgetf_NULL_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_BEAM(this, PickedUpLayerType__new_1(jr_literal(&jls_3f05292e446e, "BEAM")))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_MINE(this, PickedUpLayerType__new_1(jr_literal(&jls_915c8b2d3863, "MINE")))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_PROJECTILE(this, PickedUpLayerType__new_1(jr_literal(&jls_cce7b843a994, "PROJECTILE")))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_ENHANCEMENT(this, PickedUpLayerType__new_1(jr_literal(&jls_f2d0ce9b355f, "Enhancement")))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_MORPH(this, PickedUpLayerType__new_1(jr_literal(&jls_1f38150d3f10, "Morph")))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_PART(this, PickedUpLayerType__new_1(jr_literal(&jls_0a72409ec6ab, "Part")))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_HEAL(this, PickedUpLayerType__new_1(jr_literal(&jls_5ecd8ddf4a96, "Heal")))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_LIFE(this, PickedUpLayerType__new_1(jr_literal(&jls_cecc9e670986, "Life")))
    if (jexc != 0) {
        return 0
    }
    PickedUpLayerTypeFactory__uset_POINTS(this, PickedUpLayerType__new_1(jr_literal(&jls_589ad939af7d, "Points")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PickedUpLayerTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PickedUpLayerTypeFactory__initFields(this)
    return 0
}
func PickedUpLayerTypeFactory__new_0() int64 {
    PickedUpLayerTypeFactory__clinit()
    var this int64 = jnew(jcid_PickedUpLayerTypeFactory, jsize_PickedUpLayerTypeFactory)
    _ = this
    PickedUpLayerTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PickedUpLayerTypeFactory__s_getInstance_0() int64 {
    PickedUpLayerTypeFactory__clinit()
        return PickedUpLayerTypeFactory__sget_instance()
    return 0
    return 0
}
var jls_3f05292e446e int64 = 0
var jls_915c8b2d3863 int64 = 0
var jls_cce7b843a994 int64 = 0
var jls_f2d0ce9b355f int64 = 0
var jls_1f38150d3f10 int64 = 0
var jls_0a72409ec6ab int64 = 0
var jls_5ecd8ddf4a96 int64 = 0
var jls_cecc9e670986 int64 = 0
var jls_589ad939af7d int64 = 0

