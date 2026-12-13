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
// jpackage org.allbinary.string

// jclass CommonStateStrings extends Object
// jfield CommonStateStrings CONTEXT FINISH CREATE START RESTART RESUME PAUSE STOP DESTROY BIND ON_SAVE_INSTANCE_STATE ON_START_COMMAND
var CommonStateStrings__sinit int64 = 0
var CommonStateStrings__sv_instance int64 = 0
func CommonStateStrings__sget_instance() int64 {
    CommonStateStrings__clinit()
    return CommonStateStrings__sv_instance
    return 0
}
func CommonStateStrings__sset_instance(v int64) int64 {
    CommonStateStrings__clinit()
    CommonStateStrings__sv_instance = v
    return v
    return 0
}
func CommonStateStrings__clinit() int64 {
    if (CommonStateStrings__sinit != 0) {
        return 0
    }
    CommonStateStrings__sinit = 1
    Object__clinit()
    CommonStateStrings__sv_instance = CommonStateStrings__new_0()
    return 0
    return 0
}
func CommonStateStrings__initFields(this int64) int64 {
    CommonStateStrings__uset_CONTEXT(this, jr_literal(&jls_3d34cf9639bb, "Context: "))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_FINISH(this, jr_literal(&jls_9239bcb6b19b, "finish"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_CREATE(this, jr_literal(&jls_fc10e7f152a3, "onCreate"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_START(this, jr_literal(&jls_dfbceb88701a, "onStart"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_RESTART(this, jr_literal(&jls_2c8260a02a90, "onRestart"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_RESUME(this, jr_literal(&jls_438847b5b25a, "onResume"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_PAUSE(this, jr_literal(&jls_9aa011b7272c, "onPause"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_STOP(this, jr_literal(&jls_2d0b24a0b706, "onStop"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_DESTROY(this, jr_literal(&jls_c7e85267b9ce, "onDestroy"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_BIND(this, jr_literal(&jls_d138ff9b7509, "onBind"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_ON_SAVE_INSTANCE_STATE(this, jr_literal(&jls_7de8da47ddb3, "onSaveInstanceState"))
    if (jexc != 0) {
        return 0
    }
    CommonStateStrings__uset_ON_START_COMMAND(this, jr_literal(&jls_fc5e13bf1991, "onStartCommand"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CommonStateStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CommonStateStrings__initFields(this)
    return 0
}
func CommonStateStrings__new_0() int64 {
    CommonStateStrings__clinit()
    var this int64 = jnew(jcid_CommonStateStrings, jsize_CommonStateStrings)
    _ = this
    CommonStateStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CommonStateStrings__s_getInstance_0() int64 {
    CommonStateStrings__clinit()
        return CommonStateStrings__sget_instance()
    return 0
    return 0
}
var jls_3d34cf9639bb int64 = 0
var jls_9239bcb6b19b int64 = 0
var jls_fc10e7f152a3 int64 = 0
var jls_dfbceb88701a int64 = 0
var jls_2c8260a02a90 int64 = 0
var jls_438847b5b25a int64 = 0
var jls_9aa011b7272c int64 = 0
var jls_2d0b24a0b706 int64 = 0
var jls_c7e85267b9ce int64 = 0
var jls_d138ff9b7509 int64 = 0
var jls_7de8da47ddb3 int64 = 0
var jls_fc5e13bf1991 int64 = 0

