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
// jpackage org.allbinary.logic.system.os

// jclass OperatingSystemFactory extends Object
// jfield OperatingSystemFactory logUtil commonStrings genericOperatingSystem hasDetected
var OperatingSystemFactory__sinit int64 = 0
var OperatingSystemFactory__sv_instance int64 = 0
func OperatingSystemFactory__sget_instance() int64 {
    OperatingSystemFactory__clinit()
    return OperatingSystemFactory__sv_instance
    return 0
}
func OperatingSystemFactory__sset_instance(v int64) int64 {
    OperatingSystemFactory__clinit()
    OperatingSystemFactory__sv_instance = v
    return v
    return 0
}
func OperatingSystemFactory__clinit() int64 {
    if (OperatingSystemFactory__sinit != 0) {
        return 0
    }
    OperatingSystemFactory__sinit = 1
    Object__clinit()
    OperatingSystemFactory__sv_instance = OperatingSystemFactory__new_0()
    return 0
    return 0
}
func OperatingSystemFactory__initFields(this int64) int64 {
    OperatingSystemFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OperatingSystemFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OperatingSystemFactory__uset_genericOperatingSystem(this, NoOperatingSystem__sget_NO_OPERATING_SYSTEM())
    if (jexc != 0) {
        return 0
    }
    OperatingSystemFactory__uset_hasDetected(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OperatingSystemFactory__s_getInstance_0() int64 {
    OperatingSystemFactory__clinit()
        return OperatingSystemFactory__sget_instance()
    return 0
    return 0
}
func OperatingSystemFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OperatingSystemFactory__initFields(this)
    return 0
    return 0
}
func OperatingSystemFactory__new_0() int64 {
    OperatingSystemFactory__clinit()
    var this int64 = jnew(jcid_OperatingSystemFactory, jsize_OperatingSystemFactory)
    _ = this
    OperatingSystemFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OperatingSystemFactory__m_getOperatingSystemInstance_0(this int64) int64 {
        for {
            var l_operatingSystems int64 = OperatingSystems__s_getInstance_0()
            _ = l_operatingSystems
            if (jexc != 0) {
    break
    }
            var l_systemProperties int64 = SystemProperties__s_getInstance_0()
            _ = l_systemProperties
            if (jexc != 0) {
    break
    }
            var l_osName int64 = jm_getName_0(l_systemProperties)
            _ = l_osName
            if (jexc != 0) {
    break
    }
            var l_osArch int64 = jm_getArch_0(l_systemProperties)
            _ = l_osArch
            if (jexc != 0) {
    break
    }
            var l_osVersion int64 = jm_getVersion_0(l_systemProperties)
            _ = l_osVersion
            if (jexc != 0) {
    break
    }
            if jt(jnot(OperatingSystemFactory__uget_hasDetected(this))) {
                jm_putF_3__hSOS(OperatingSystemFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_387f861a8da1, "osName: "), l_osName), this, jgetf_GET_INSTANCE(OperatingSystemFactory__uget_commonStrings(this)))
                if (jexc != 0) {
    break
    }
                OperatingSystemFactory__uset_hasDetected(this, 1)
                if jt(jb(jm_indexOf_1__hS(l_osName, jgetf_LINUX(l_operatingSystems)) >= 0)) {
                    if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
                        jm_putF_3__hSOS(OperatingSystemFactory__uget_logUtil(this), jr_literal(&jls_ab41c1aa2384, "Found a Linux OS"), this, jgetf_GET_INSTANCE(OperatingSystemFactory__uget_commonStrings(this)))
                        if (jexc != 0) {
    break
    }
                    }
                    OperatingSystemFactory__uset_genericOperatingSystem(this, jm_getOperatingSystemInstance_0(LinuxOperatingSystemFactory__s_getInstance_0()))
                    if (jexc != 0) {
    break
    }
                } else if jt(jb(jm_indexOf_1__hS(l_osName, jgetf_WINDOWS(l_operatingSystems)) >= 0)) {
                    if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
                        jm_putF_3__hSOS(OperatingSystemFactory__uget_logUtil(this), jr_literal(&jls_f21fd42658ef, "Found a Windows OS"), this, jgetf_GET_INSTANCE(OperatingSystemFactory__uget_commonStrings(this)))
                        if (jexc != 0) {
    break
    }
                    }
                    OperatingSystemFactory__uset_genericOperatingSystem(this, jm_getOperatingSystemInstance_0(WindowsOperatingSystemFactory__s_getInstance_0()))
                    if (jexc != 0) {
    break
    }
                } else if jt(jb(jm_indexOf_1__hS(l_osName, jgetf_SOLARIS(l_operatingSystems)) >= 0)) {
                    if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
                        jm_putF_3__hSOS(OperatingSystemFactory__uget_logUtil(this), jr_literal(&jls_9efe4995ac0d, "Found a Solaris OS"), this, jgetf_GET_INSTANCE(OperatingSystemFactory__uget_commonStrings(this)))
                        if (jexc != 0) {
    break
    }
                    }
                    OperatingSystemFactory__uset_genericOperatingSystem(this, jm_getOperatingSystemInstance_0(SolarisOperatingSystemFactory__s_getInstance_0()))
                    if (jexc != 0) {
    break
    }
                } else {
                    jthrow(Exception__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_df58fbd76d7d, "OS Not Supported: ")), l_osName))))
                    if (jexc != 0) {
    break
    }
                }
                var l_log int64 = LogFactory__s_getInstanceF_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_1e8f780d3cc5, "OperatingSystem Info: ")), jm_toString_1__hO(StringUtil__s_getInstance_0(), OperatingSystemFactory__uget_genericOperatingSystem(this)))), this, jgetf_GET_INSTANCE(OperatingSystemFactory__uget_commonStrings(this)))
                _ = l_log
                if (jexc != 0) {
    break
    }
                jr_println(jm_toString_0(l_log))
                if (jexc != 0) {
    break
    }
                jm_putL_1__hO__xLog(OperatingSystemFactory__uget_logUtil(this), l_log)
                if (jexc != 0) {
    break
    }
            }
            return OperatingSystemFactory__uget_genericOperatingSystem(this)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
                jm_put_4__hSOSU(OperatingSystemFactory__uget_logUtil(this), jgetf_EXCEPTION(OperatingSystemFactory__uget_commonStrings(this)), this, jgetf_GET_INSTANCE(OperatingSystemFactory__uget_commonStrings(this)), l_e)
                if (jexc != 0) {
    return 0
    }
            }
            return NoOperatingSystem__sget_NO_OPERATING_SYSTEM()
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_387f861a8da1 int64 = 0
var jls_ab41c1aa2384 int64 = 0
var jls_f21fd42658ef int64 = 0
var jls_9efe4995ac0d int64 = 0
var jls_df58fbd76d7d int64 = 0
var jls_1e8f780d3cc5 int64 = 0

