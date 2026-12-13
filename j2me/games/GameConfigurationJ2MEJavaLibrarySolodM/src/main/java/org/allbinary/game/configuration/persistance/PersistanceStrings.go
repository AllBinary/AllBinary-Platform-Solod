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

// jclass PersistanceStrings extends Object
// jfield PersistanceStrings SAVING NUMBER_OF_RECORDS LOADING_ID LOAD_ALL DELETING_WITH_ID CLOSING_RECORDSTORE NOT_SAVING ERROR_LOADING ERROR_LOADING_ID ID GAME_ACTION_INPUT
var PersistanceStrings__sinit int64 = 0
var PersistanceStrings__sv_instance int64 = 0
func PersistanceStrings__sget_instance() int64 {
    PersistanceStrings__clinit()
    return PersistanceStrings__sv_instance
    return 0
}
func PersistanceStrings__sset_instance(v int64) int64 {
    PersistanceStrings__clinit()
    PersistanceStrings__sv_instance = v
    return v
    return 0
}
func PersistanceStrings__clinit() int64 {
    if (PersistanceStrings__sinit != 0) {
        return 0
    }
    PersistanceStrings__sinit = 1
    Object__clinit()
    PersistanceStrings__sv_instance = PersistanceStrings__new_0()
    return 0
    return 0
}
func PersistanceStrings__initFields(this int64) int64 {
    PersistanceStrings__uset_SAVING(this, jr_literal(&jls_b32f84295d4b, "Saving: "))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_NUMBER_OF_RECORDS(this, jr_literal(&jls_ddc2bf27b172, "Number of records: "))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_LOADING_ID(this, jr_literal(&jls_afab08c9f5e6, "Loading data with id: "))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_LOAD_ALL(this, jr_literal(&jls_f9513678f89d, "loadAll"))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_DELETING_WITH_ID(this, jr_literal(&jls_3a26db5336f3, "Deleting data with id: "))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_CLOSING_RECORDSTORE(this, jr_literal(&jls_e17fd0fab3a5, "Closing RecordStore"))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_NOT_SAVING(this, jr_literal(&jls_5d916d8cf84f, "Not Saving: "))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_ERROR_LOADING(this, jr_literal(&jls_51e4c918337c, "Error Loading gameActionInput: "))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_ERROR_LOADING_ID(this, jr_literal(&jls_220a69051e75, "Error Loading id: "))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_ID(this, jr_literal(&jls_814b24873d68, " id: "))
    if (jexc != 0) {
        return 0
    }
    PersistanceStrings__uset_GAME_ACTION_INPUT(this, jr_literal(&jls_22a7c947718f, " GameActionInput: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PersistanceStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PersistanceStrings__initFields(this)
    return 0
}
func PersistanceStrings__new_0() int64 {
    PersistanceStrings__clinit()
    var this int64 = jnew(jcid_PersistanceStrings, jsize_PersistanceStrings)
    _ = this
    PersistanceStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PersistanceStrings__s_getInstance_0() int64 {
    PersistanceStrings__clinit()
        return PersistanceStrings__sget_instance()
    return 0
    return 0
}
var jls_b32f84295d4b int64 = 0
var jls_ddc2bf27b172 int64 = 0
var jls_afab08c9f5e6 int64 = 0
var jls_f9513678f89d int64 = 0
var jls_3a26db5336f3 int64 = 0
var jls_e17fd0fab3a5 int64 = 0
var jls_5d916d8cf84f int64 = 0
var jls_51e4c918337c int64 = 0
var jls_220a69051e75 int64 = 0
var jls_814b24873d68 int64 = 0
var jls_22a7c947718f int64 = 0

