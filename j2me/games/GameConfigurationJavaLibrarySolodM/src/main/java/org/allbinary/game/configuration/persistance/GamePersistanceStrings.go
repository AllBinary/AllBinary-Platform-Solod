// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.game.configuration.persistance

// jclass GamePersistanceStrings extends Object
// jfield GamePersistanceStrings SAVED_GAME_RECORD_ID SAVED_GAME_CONFIGURATION_RECORD_ID DEFAULT_INPUT_MAPPING_RECORD_ID SAVED_INPUT_CONFIGURATION_RECORD_ID
var GamePersistanceStrings__sinit int64 = 0
var GamePersistanceStrings__sv_instance int64 = 0
func GamePersistanceStrings__sget_instance() int64 {
    GamePersistanceStrings__clinit()
    return GamePersistanceStrings__sv_instance
    return 0
}
func GamePersistanceStrings__sset_instance(v int64) int64 {
    GamePersistanceStrings__clinit()
    GamePersistanceStrings__sv_instance = v
    return v
    return 0
}
func GamePersistanceStrings__clinit() int64 {
    if (GamePersistanceStrings__sinit != 0) {
        return 0
    }
    GamePersistanceStrings__sinit = 1
    Object__clinit()
    GamePersistanceStrings__sv_instance = GamePersistanceStrings__new_0()
    return 0
    return 0
}
func GamePersistanceStrings__initFields(this int64) int64 {
    GamePersistanceStrings__uset_SAVED_GAME_RECORD_ID(this, jr_literal(&jls_e8c8f4f4a633, "_SG"))
    if (jexc != 0) {
        return 0
    }
    GamePersistanceStrings__uset_SAVED_GAME_CONFIGURATION_RECORD_ID(this, jr_literal(&jls_7d29b1be90da, "_SGC"))
    if (jexc != 0) {
        return 0
    }
    GamePersistanceStrings__uset_DEFAULT_INPUT_MAPPING_RECORD_ID(this, jr_literal(&jls_7a28ce48f771, "_DIM"))
    if (jexc != 0) {
        return 0
    }
    GamePersistanceStrings__uset_SAVED_INPUT_CONFIGURATION_RECORD_ID(this, jr_literal(&jls_09399ed794d2, "_SIC"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GamePersistanceStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GamePersistanceStrings__initFields(this)
    return 0
}
func GamePersistanceStrings__new_0() int64 {
    GamePersistanceStrings__clinit()
    var this int64 = jnew(jcid_GamePersistanceStrings, jsize_GamePersistanceStrings)
    _ = this
    GamePersistanceStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GamePersistanceStrings__s_getInstance_0() int64 {
    GamePersistanceStrings__clinit()
        return GamePersistanceStrings__sget_instance()
    return 0
    return 0
}
var jls_e8c8f4f4a633 int64 = 0
var jls_7d29b1be90da int64 = 0
var jls_7a28ce48f771 int64 = 0
var jls_09399ed794d2 int64 = 0

