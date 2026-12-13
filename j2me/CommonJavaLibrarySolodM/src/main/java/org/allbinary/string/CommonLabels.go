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

// jclass CommonLabels extends Object
// jfield CommonLabels WIDTH_LABEL HEIGHT_LABEL END_LABEL TOTAL_LABEL INDEX_LABEL START_LABEL COMMAND_LABEL NAME_LABEL START ELAPSED CURRENT NEXT ITEM_LABEL RESULT_ COLON_SEP
var CommonLabels__sinit int64 = 0
var CommonLabels__sv_instance int64 = 0
func CommonLabels__sget_instance() int64 {
    CommonLabels__clinit()
    return CommonLabels__sv_instance
    return 0
}
func CommonLabels__sset_instance(v int64) int64 {
    CommonLabels__clinit()
    CommonLabels__sv_instance = v
    return v
    return 0
}
func CommonLabels__clinit() int64 {
    if (CommonLabels__sinit != 0) {
        return 0
    }
    CommonLabels__sinit = 1
    Object__clinit()
    CommonLabels__sv_instance = CommonLabels__new_0()
    return 0
    return 0
}
func CommonLabels__initFields(this int64) int64 {
    CommonLabels__uset_WIDTH_LABEL(this, jr_literal(&jls_c2e670add019, " Width: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_HEIGHT_LABEL(this, jr_literal(&jls_725b5debfc1e, " Height: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_END_LABEL(this, jr_literal(&jls_b16cac5d7499, "End: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_TOTAL_LABEL(this, jr_literal(&jls_c7a49893d174, "Total: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_INDEX_LABEL(this, jr_literal(&jls_92e56be19672, "index: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_START_LABEL(this, jr_literal(&jls_c045a1e8cef9, "Start: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_COMMAND_LABEL(this, jr_literal(&jls_ca5e851cd26b, "Command: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_NAME_LABEL(this, jr_literal(&jls_06c189f44fdc, "Name: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_START(this, CommonLabels__uget_START_LABEL(this))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_ELAPSED(this, jr_literal(&jls_90926fa11e82, " Elapsed: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_CURRENT(this, jr_literal(&jls_34a6f0541787, " Current: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_NEXT(this, jr_literal(&jls_c0f44ba56073, "Next"))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_ITEM_LABEL(this, jr_literal(&jls_dc3e8e82857a, "Item: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_RESULT_(this, jr_literal(&jls_8f1fc94bdb84, "Result: "))
    if (jexc != 0) {
        return 0
    }
    CommonLabels__uset_COLON_SEP(this, jr_literal(&jls_ceff3f4d9179, ": "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CommonLabels__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CommonLabels__initFields(this)
    return 0
}
func CommonLabels__new_0() int64 {
    CommonLabels__clinit()
    var this int64 = jnew(jcid_CommonLabels, jsize_CommonLabels)
    _ = this
    CommonLabels__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CommonLabels__s_getInstance_0() int64 {
    CommonLabels__clinit()
        return CommonLabels__sget_instance()
    return 0
    return 0
}
var jls_c2e670add019 int64 = 0
var jls_725b5debfc1e int64 = 0
var jls_b16cac5d7499 int64 = 0
var jls_c7a49893d174 int64 = 0
var jls_92e56be19672 int64 = 0
var jls_c045a1e8cef9 int64 = 0
var jls_ca5e851cd26b int64 = 0
var jls_06c189f44fdc int64 = 0
var jls_90926fa11e82 int64 = 0
var jls_34a6f0541787 int64 = 0
var jls_c0f44ba56073 int64 = 0
var jls_dc3e8e82857a int64 = 0
var jls_8f1fc94bdb84 int64 = 0
var jls_ceff3f4d9179 int64 = 0

