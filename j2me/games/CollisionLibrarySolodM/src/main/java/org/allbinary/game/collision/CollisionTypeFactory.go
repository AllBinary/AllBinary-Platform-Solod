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
// jpackage org.allbinary.game.collision

// jclass CollisionTypeFactory extends Object
// jfield CollisionTypeFactory NONE DAMAGE PICKUP COLLISION
var CollisionTypeFactory__sinit int64 = 0
var CollisionTypeFactory__sv_SINGLETON int64 = 0
func CollisionTypeFactory__sget_SINGLETON() int64 {
    CollisionTypeFactory__clinit()
    return CollisionTypeFactory__sv_SINGLETON
    return 0
}
func CollisionTypeFactory__sset_SINGLETON(v int64) int64 {
    CollisionTypeFactory__clinit()
    CollisionTypeFactory__sv_SINGLETON = v
    return v
    return 0
}
func CollisionTypeFactory__clinit() int64 {
    if (CollisionTypeFactory__sinit != 0) {
        return 0
    }
    CollisionTypeFactory__sinit = 1
    Object__clinit()
    CollisionTypeFactory__sv_SINGLETON = CollisionTypeFactory__new_0()
    return 0
    return 0
}
func CollisionTypeFactory__initFields(this int64) int64 {
    CollisionTypeFactory__uset_NONE(this, CollisionType__new_1(jr_literal(&jls_fa1f59a407fd, "None")))
    if (jexc != 0) {
        return 0
    }
    CollisionTypeFactory__uset_DAMAGE(this, CollisionType__new_1(jr_literal(&jls_b0fb3c18d520, "Damage")))
    if (jexc != 0) {
        return 0
    }
    CollisionTypeFactory__uset_PICKUP(this, CollisionType__new_1(jr_literal(&jls_41833e63882f, "Pickup")))
    if (jexc != 0) {
        return 0
    }
    CollisionTypeFactory__uset_COLLISION(this, CollisionType__new_1(jr_literal(&jls_73aef5855630, "Collision")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CollisionTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CollisionTypeFactory__initFields(this)
    return 0
}
func CollisionTypeFactory__new_0() int64 {
    CollisionTypeFactory__clinit()
    var this int64 = jnew(jcid_CollisionTypeFactory, jsize_CollisionTypeFactory)
    _ = this
    CollisionTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollisionTypeFactory__s_getInstance_0() int64 {
    CollisionTypeFactory__clinit()
        return CollisionTypeFactory__sget_SINGLETON()
    return 0
    return 0
}
var jls_fa1f59a407fd int64 = 0
var jls_b0fb3c18d520 int64 = 0
var jls_41833e63882f int64 = 0
var jls_73aef5855630 int64 = 0

