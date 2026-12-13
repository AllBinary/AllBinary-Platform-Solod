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

// jclass CommonStrings extends Object
// jfield CommonStrings EMPTY CREATE_IMAGE PLEASE_WAIT PLEASE_WAIT_FOR_SERVER PERIODS LOADING CONSTRUCTOR START END EXCEPTION EXCEPTION_LABEL CLEANUP INIT CLOSE UP DOWN LEFT RIGHT DIRECTION_NAME CREATE REMOVE UPDATE DELETE delete LOAD SAVE ADD DROP INSERT VISIT START_METHOD_NAME END_METHOD_NAME GET PROCESS GET_INSTANCE GET_LIST RUN START_RUNNABLE RUNNING END_RUNNABLE DISABLE ENABLE SUCCESS FAILURE NOT_IMPLEMENTED UNKNOWN ON_EVENT IS_VALID TOSTRING ADD_LISTENER REMOVE_LISTENER SIZE
var CommonStrings__sinit int64 = 0
var CommonStrings__sv_instance int64 = 0
func CommonStrings__sget_instance() int64 {
    CommonStrings__clinit()
    return CommonStrings__sv_instance
    return 0
}
func CommonStrings__sset_instance(v int64) int64 {
    CommonStrings__clinit()
    CommonStrings__sv_instance = v
    return v
    return 0
}
func CommonStrings__clinit() int64 {
    if (CommonStrings__sinit != 0) {
        return 0
    }
    CommonStrings__sinit = 1
    Object__clinit()
    CommonStrings__sv_instance = CommonStrings__new_0()
    return 0
    return 0
}
func CommonStrings__initFields(this int64) int64 {
    CommonStrings__uset_EMPTY(this, jr_literal(&jls_67022915bc50, "Empty"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_CREATE_IMAGE(this, jr_literal(&jls_c7659568aff3, "createImage"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_PLEASE_WAIT(this, jr_literal(&jls_a6c792ca9707, "Please Wait"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_PLEASE_WAIT_FOR_SERVER(this, jr_literal(&jls_9ba010759c6d, "Please Wait Getting Data From Server..."))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_PERIODS(this, jr_literal(&jls_f24aac09846f, "..."))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_LOADING(this, jr_literal(&jls_c2e75e70c3e0, "Loading..."))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_CONSTRUCTOR(this, jr_literal(&jls_772a5a442dff, "Constructor"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_START(this, jr_literal(&jls_f639016ee9fc, "Start"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_END(this, jr_literal(&jls_73aac51a19fc, "End"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_EXCEPTION(this, jr_literal(&jls_970ebae7d2a4, "Exception"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_EXCEPTION_LABEL(this, jr_literal(&jls_65078d1a9ec5, "Exception: "))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_CLEANUP(this, jr_literal(&jls_26b88260de41, "cleanup"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_INIT(this, jr_literal(&jls_ecaa754615aa, "init"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_CLOSE(this, jr_literal(&jls_82b08a604784, "close"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_UP(this, jr_literal(&jls_b01f85914712, "up"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_DOWN(this, jr_literal(&jls_b3b9ae30baa5, "down"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_LEFT(this, jr_literal(&jls_6be65a153d20, "left"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_RIGHT(this, jr_literal(&jls_5169db6d7d35, "right"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_DIRECTION_NAME(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(4), 0, CommonStrings__uget_DOWN(this)), 1, CommonStrings__uget_LEFT(this)), 2, CommonStrings__uget_RIGHT(this)), 3, CommonStrings__uget_UP(this)))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_CREATE(this, jr_literal(&jls_1ebdea626d04, "Create"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_REMOVE(this, jr_literal(&jls_8bba1aa40202, "Remove"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_UPDATE(this, jr_literal(&jls_6f3c7c53b51d, "Update"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_DELETE(this, jr_literal(&jls_a62d464f7d78, "Delete"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_delete(this, jr_literal(&jls_9bead2a5e7c0, "delete"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_LOAD(this, jr_literal(&jls_9c4079dab422, "load"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_SAVE(this, jr_literal(&jls_c1752733a26f, "save"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_ADD(this, jr_literal(&jls_407f92c8ba6f, "Add"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_DROP(this, jr_literal(&jls_e1fd92642646, "Drop"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_INSERT(this, jr_literal(&jls_009e66713c2a, "Insert"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_VISIT(this, jr_literal(&jls_a03dc981f84f, "visit"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_START_METHOD_NAME(this, CommonStrings__uget_START(this))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_END_METHOD_NAME(this, jr_literal(&jls_b2686d326fe7, "end"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_GET(this, jr_literal(&jls_648d7fb7fdec, "get"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_PROCESS(this, jr_literal(&jls_15759fc5190a, "process"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_GET_INSTANCE(this, jr_literal(&jls_11ad02c29046, "getInstance"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_GET_LIST(this, jr_literal(&jls_c502f2219221, "getList"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_RUN(this, jr_literal(&jls_a6ef478c5563, "run"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_START_RUNNABLE(this, jr_literal(&jls_0607a4062c54, "Start Runnable"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_RUNNING(this, jr_literal(&jls_2b7871b1d2c7, "Running"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_END_RUNNABLE(this, jr_literal(&jls_cbaa8bbd0a09, "End Runnable"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_DISABLE(this, jr_literal(&jls_b637e57d320c, "disable"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_ENABLE(this, jr_literal(&jls_336339f3ffad, "enable"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_SUCCESS(this, jr_literal(&jls_dc439723fa9b, "Command Success"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_FAILURE(this, jr_literal(&jls_43ead36e34a5, "Command Failed"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_NOT_IMPLEMENTED(this, jr_literal(&jls_d5b3669a95c4, "Not Implemented"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_UNKNOWN(this, jr_literal(&jls_689b7585c7f3, "Unknown"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_ON_EVENT(this, jr_literal(&jls_ebfeabdf5722, "onEvent"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_IS_VALID(this, jr_literal(&jls_fa15146a6e8c, "isValid"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_TOSTRING(this, jr_literal(&jls_a373d6dc82e8, "toString"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_ADD_LISTENER(this, jr_literal(&jls_b94d57783a34, "addListener"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_REMOVE_LISTENER(this, jr_literal(&jls_79794c32498d, "removeListener"))
    if (jexc != 0) {
        return 0
    }
    CommonStrings__uset_SIZE(this, jr_literal(&jls_1eb3b08a3470, "size"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CommonStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CommonStrings__initFields(this)
    return 0
}
func CommonStrings__new_0() int64 {
    CommonStrings__clinit()
    var this int64 = jnew(jcid_CommonStrings, jsize_CommonStrings)
    _ = this
    CommonStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CommonStrings__s_getInstance_0() int64 {
    CommonStrings__clinit()
        return CommonStrings__sget_instance()
    return 0
    return 0
}
var jls_67022915bc50 int64 = 0
var jls_c7659568aff3 int64 = 0
var jls_a6c792ca9707 int64 = 0
var jls_9ba010759c6d int64 = 0
var jls_f24aac09846f int64 = 0
var jls_c2e75e70c3e0 int64 = 0
var jls_772a5a442dff int64 = 0
var jls_f639016ee9fc int64 = 0
var jls_73aac51a19fc int64 = 0
var jls_970ebae7d2a4 int64 = 0
var jls_65078d1a9ec5 int64 = 0
var jls_26b88260de41 int64 = 0
var jls_ecaa754615aa int64 = 0
var jls_82b08a604784 int64 = 0
var jls_b01f85914712 int64 = 0
var jls_b3b9ae30baa5 int64 = 0
var jls_6be65a153d20 int64 = 0
var jls_5169db6d7d35 int64 = 0
var jls_1ebdea626d04 int64 = 0
var jls_8bba1aa40202 int64 = 0
var jls_6f3c7c53b51d int64 = 0
var jls_a62d464f7d78 int64 = 0
var jls_9bead2a5e7c0 int64 = 0
var jls_9c4079dab422 int64 = 0
var jls_c1752733a26f int64 = 0
var jls_407f92c8ba6f int64 = 0
var jls_e1fd92642646 int64 = 0
var jls_009e66713c2a int64 = 0
var jls_a03dc981f84f int64 = 0
var jls_b2686d326fe7 int64 = 0
var jls_648d7fb7fdec int64 = 0
var jls_15759fc5190a int64 = 0
var jls_11ad02c29046 int64 = 0
var jls_c502f2219221 int64 = 0
var jls_a6ef478c5563 int64 = 0
var jls_0607a4062c54 int64 = 0
var jls_2b7871b1d2c7 int64 = 0
var jls_cbaa8bbd0a09 int64 = 0
var jls_b637e57d320c int64 = 0
var jls_336339f3ffad int64 = 0
var jls_dc439723fa9b int64 = 0
var jls_43ead36e34a5 int64 = 0
var jls_d5b3669a95c4 int64 = 0
var jls_689b7585c7f3 int64 = 0
var jls_ebfeabdf5722 int64 = 0
var jls_fa15146a6e8c int64 = 0
var jls_a373d6dc82e8 int64 = 0
var jls_b94d57783a34 int64 = 0
var jls_79794c32498d int64 = 0
var jls_1eb3b08a3470 int64 = 0

