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

// jclass CollidableAlwaysPickupNeverCollideBehaviorFactory extends CollidableBaseBehaviorFactory
// jfield CollidableAlwaysPickupNeverCollideBehaviorFactory instance
var CollidableAlwaysPickupNeverCollideBehaviorFactory__sinit int64 = 0
var CollidableAlwaysPickupNeverCollideBehaviorFactory__sv_instanceC int64 = 0
func CollidableAlwaysPickupNeverCollideBehaviorFactory__sget_instanceC() int64 {
    CollidableAlwaysPickupNeverCollideBehaviorFactory__clinit()
    return CollidableAlwaysPickupNeverCollideBehaviorFactory__sv_instanceC
    return 0
}
func CollidableAlwaysPickupNeverCollideBehaviorFactory__sset_instanceC(v int64) int64 {
    CollidableAlwaysPickupNeverCollideBehaviorFactory__clinit()
    CollidableAlwaysPickupNeverCollideBehaviorFactory__sv_instanceC = v
    return v
    return 0
}
func CollidableAlwaysPickupNeverCollideBehaviorFactory__clinit() int64 {
    if (CollidableAlwaysPickupNeverCollideBehaviorFactory__sinit != 0) {
        return 0
    }
    CollidableAlwaysPickupNeverCollideBehaviorFactory__sinit = 1
    CollidableBaseBehaviorFactory__clinit()
    CollidableAlwaysPickupNeverCollideBehaviorFactory__sv_instanceC = CollidableAlwaysPickupNeverCollideBehaviorFactory__new_0()
    return 0
    return 0
}
func CollidableAlwaysPickupNeverCollideBehaviorFactory__initFields(this int64) int64 {
    CollidableAlwaysPickupNeverCollideBehaviorFactory__uset_instance(this, CollidableAlwaysPickupNeverCollideBehavior__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CollidableAlwaysPickupNeverCollideBehaviorFactory__init_0(this int64) int64 {
    CollidableBaseBehaviorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CollidableAlwaysPickupNeverCollideBehaviorFactory__initFields(this)
    return 0
}
func CollidableAlwaysPickupNeverCollideBehaviorFactory__new_0() int64 {
    CollidableAlwaysPickupNeverCollideBehaviorFactory__clinit()
    var this int64 = jnew(jcid_CollidableAlwaysPickupNeverCollideBehaviorFactory, jsize_CollidableAlwaysPickupNeverCollideBehaviorFactory)
    _ = this
    CollidableAlwaysPickupNeverCollideBehaviorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollidableAlwaysPickupNeverCollideBehaviorFactory__s_getInstance_0() int64 {
    CollidableAlwaysPickupNeverCollideBehaviorFactory__clinit()
        return CollidableAlwaysPickupNeverCollideBehaviorFactory__sget_instanceC()
    return 0
    return 0
}
func CollidableAlwaysPickupNeverCollideBehaviorFactory__m_createBehavior_0(this int64) int64 {
        return CollidableAlwaysPickupNeverCollideBehaviorFactory__uget_instance(this)
    return 0
    return 0
}

