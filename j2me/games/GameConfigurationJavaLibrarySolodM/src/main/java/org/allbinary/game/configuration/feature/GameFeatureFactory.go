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
// jpackage org.allbinary.game.configuration.feature

// jclass GameFeatureFactory extends Object
// jfield GameFeatureFactory SOUND MUSIC SCREEN_SHAKE POST_IMAGE_LOADING_MODIFICATION HEALTH_BARS DAMAGE_FLOATERS GAME_INPUT_LAYER_PROCESSOR ARTIFICIAL_INTELLEGENCE_PROCESSOR COLLIDABLE_INTERFACE_LAYER_PROCESSOR TICKABLE_LAYER_PROCESSOR CHEATING DROPPED_ITEMS DROPPED_ITEMS_FROM_DEATH TEST_DESTROYED_LAYER_PROCESSOR COLLISIONS_WITH_SOURCE COLLISIONS_FORCED_TWO_DIMENSIONAL
var GameFeatureFactory__sinit int64 = 0
var GameFeatureFactory__sv_instance int64 = 0
func GameFeatureFactory__sget_instance() int64 {
    GameFeatureFactory__clinit()
    return GameFeatureFactory__sv_instance
    return 0
}
func GameFeatureFactory__sset_instance(v int64) int64 {
    GameFeatureFactory__clinit()
    GameFeatureFactory__sv_instance = v
    return v
    return 0
}
func GameFeatureFactory__clinit() int64 {
    if (GameFeatureFactory__sinit != 0) {
        return 0
    }
    GameFeatureFactory__sinit = 1
    Object__clinit()
    GameFeatureFactory__sv_instance = GameFeatureFactory__new_0()
    return 0
    return 0
}
func GameFeatureFactory__initFields(this int64) int64 {
    GameFeatureFactory__uset_SOUND(this, GameFeature__new_1(jr_literal(&jls_315e2eb4ea37, "Sound")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_MUSIC(this, GameFeature__new_1(jr_literal(&jls_5b7fd1ce3301, "Music")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_SCREEN_SHAKE(this, Feature__new_1(jr_literal(&jls_f0d1d91d8a2b, "Screen Shake")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_POST_IMAGE_LOADING_MODIFICATION(this, Feature__new_1(jr_literal(&jls_28b0e44eceb6, "Post Image Loading Modification (Scaling, Rotation, or Other)")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_HEALTH_BARS(this, GameFeature__new_1(jr_literal(&jls_a77412813201, "Health Bars")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_DAMAGE_FLOATERS(this, GameFeature__new_1(jr_literal(&jls_a9d6cd7cb7d2, "Damage Floaters")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_GAME_INPUT_LAYER_PROCESSOR(this, GameFeature__new_1(jr_literal(&jls_dce224fb6a49, "Game Input Layer Processor")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_ARTIFICIAL_INTELLEGENCE_PROCESSOR(this, GameFeature__new_1(jr_literal(&jls_18fbf473730e, "Artificial Intelligence Layer Processor")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_COLLIDABLE_INTERFACE_LAYER_PROCESSOR(this, GameFeature__new_1(jr_literal(&jls_bd6632427102, "Collidable Interface Layer Processor")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_TICKABLE_LAYER_PROCESSOR(this, GameFeature__new_1(jr_literal(&jls_3431c41b91ed, "Tickable Layer Processor")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_CHEATING(this, GameFeature__new_1(jr_literal(&jls_b02cba9bf2e2, "Cheating")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_DROPPED_ITEMS(this, GameFeature__new_1(jr_literal(&jls_66440bd5acd1, "Drops")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_DROPPED_ITEMS_FROM_DEATH(this, GameFeature__new_1(jr_literal(&jls_813e309d8607, "Drops from Dead")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_TEST_DESTROYED_LAYER_PROCESSOR(this, GameFeature__new_1(jr_literal(&jls_0645f45c51cc, "Destroyed Layer Processor")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_COLLISIONS_WITH_SOURCE(this, GameFeature__new_1(jr_literal(&jls_12c10c741172, "Allow Collisions With Source")))
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__uset_COLLISIONS_FORCED_TWO_DIMENSIONAL(this, GameFeature__new_1(jr_literal(&jls_6060298959cb, "Collisions Forced Two Dimensional")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameFeatureFactory__s_getInstance_0() int64 {
    GameFeatureFactory__clinit()
        return GameFeatureFactory__sget_instance()
    return 0
    return 0
}
func GameFeatureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameFeatureFactory__initFields(this)
    return 0
    return 0
}
func GameFeatureFactory__new_0() int64 {
    GameFeatureFactory__clinit()
    var this int64 = jnew(jcid_GameFeatureFactory, jsize_GameFeatureFactory)
    _ = this
    GameFeatureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_315e2eb4ea37 int64 = 0
var jls_5b7fd1ce3301 int64 = 0
var jls_f0d1d91d8a2b int64 = 0
var jls_28b0e44eceb6 int64 = 0
var jls_a77412813201 int64 = 0
var jls_a9d6cd7cb7d2 int64 = 0
var jls_dce224fb6a49 int64 = 0
var jls_18fbf473730e int64 = 0
var jls_bd6632427102 int64 = 0
var jls_3431c41b91ed int64 = 0
var jls_b02cba9bf2e2 int64 = 0
var jls_66440bd5acd1 int64 = 0
var jls_813e309d8607 int64 = 0
var jls_0645f45c51cc int64 = 0
var jls_12c10c741172 int64 = 0
var jls_6060298959cb int64 = 0

