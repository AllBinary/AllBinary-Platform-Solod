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
// jpackage org.allbinary.midlet

// jclass ProgressMidlet extends AllBinaryMidlet
// jfield ProgressMidlet logUtil abeClientInformation
var ProgressMidlet__sinit int64 = 0
func ProgressMidlet__clinit() int64 {
    if (ProgressMidlet__sinit != 0) {
        return 0
    }
    ProgressMidlet__sinit = 1
    AllBinaryMidlet__clinit()
    return 0
    return 0
}
func ProgressMidlet__initFields(this int64) int64 {
    ProgressMidlet__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ProgressMidlet__init_1(this int64, p_clientInformationFactory int64) int64 {
    var l_clientInformationFactory int64 = p_clientInformationFactory
    _ = l_clientInformationFactory
    AllBinaryMidlet__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ProgressMidlet__initFields(this)
        jm_preInit_0(this)
        if (jexc != 0) {
    return 0
    }
        ProgressMidlet__uset_abeClientInformation(this, jm_getInstance_0(l_clientInformationFactory))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressMidlet__new_1(p_clientInformationFactory int64) int64 {
    ProgressMidlet__clinit()
    var this int64 = jnew(jcid_ProgressMidlet, jsize_ProgressMidlet)
    _ = this
    ProgressMidlet__init_1(this, p_clientInformationFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ProgressMidlet__m_preInit_0(this int64) int64 {
    return 0
    return 0
}
func ProgressMidlet__m_exitProgress_1__pZ(this int64, p_isProgress int64) int64 {
    var l_isProgress int64 = p_isProgress
    _ = l_isProgress
        var l_processor int64 = jm_getExitInstance_1__hO(MidletExitProcessorFactory__s_getInstance_0(), this)
        _ = l_processor
        if (jexc != 0) {
    return 0
    }
        for {
            var l_primaryThreadPool int64 = PrimaryThreadPool__s_getInstance_0()
            _ = l_primaryThreadPool
            if (jexc != 0) {
    break
    }
            var l_runnable int64 = ExitRunnable__new_3(this, l_processor, l_isProgress)
            _ = l_runnable
            if (jexc != 0) {
    break
    }
            jm_runTask_1__hO__xRunnable(l_primaryThreadPool, l_runnable)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(ProgressMidlet__uget_logUtil(this), jgetf_EXCEPTION(ProgressMidlet__uget_commonStrings(this)), this, jr_literal(&jls_2a29b5823e77, "exit"), l_e)
            if (jexc != 0) {
    return 0
    }
            for {
                jm_process_0(l_processor)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e2 int64 = jexc
_ = l_e2
                jexc = 0
                jm_put_4__hSOSU(ProgressMidlet__uget_logUtil(this), jgetf_EXCEPTION(ProgressMidlet__uget_commonStrings(this)), this, jr_literal(&jls_2a29b5823e77, "exit"), l_e)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_2a29b5823e77 int64 = 0

