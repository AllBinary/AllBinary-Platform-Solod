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
// jpackage org.allbinary.logic.system.os.linux

// jclass LinuxOperatingSystemFactory extends Object
// jfield LinuxOperatingSystemFactory logUtil
var LinuxOperatingSystemFactory__sinit int64 = 0
var LinuxOperatingSystemFactory__sv_instance int64 = 0
func LinuxOperatingSystemFactory__sget_instance() int64 {
    LinuxOperatingSystemFactory__clinit()
    return LinuxOperatingSystemFactory__sv_instance
    return 0
}
func LinuxOperatingSystemFactory__sset_instance(v int64) int64 {
    LinuxOperatingSystemFactory__clinit()
    LinuxOperatingSystemFactory__sv_instance = v
    return v
    return 0
}
func LinuxOperatingSystemFactory__clinit() int64 {
    if (LinuxOperatingSystemFactory__sinit != 0) {
        return 0
    }
    LinuxOperatingSystemFactory__sinit = 1
    Object__clinit()
    LinuxOperatingSystemFactory__sv_instance = LinuxOperatingSystemFactory__new_0()
    return 0
    return 0
}
func LinuxOperatingSystemFactory__initFields(this int64) int64 {
    LinuxOperatingSystemFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LinuxOperatingSystemFactory__s_getInstance_0() int64 {
    LinuxOperatingSystemFactory__clinit()
        return LinuxOperatingSystemFactory__sget_instance()
    return 0
    return 0
}
func LinuxOperatingSystemFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LinuxOperatingSystemFactory__initFields(this)
    return 0
    return 0
}
func LinuxOperatingSystemFactory__new_0() int64 {
    LinuxOperatingSystemFactory__clinit()
    var this int64 = jnew(jcid_LinuxOperatingSystemFactory, jsize_LinuxOperatingSystemFactory)
    _ = this
    LinuxOperatingSystemFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LinuxOperatingSystemFactory__m_getOperatingSystemInstance_0(this int64) int64 {
        for {
            var l_operatingSystems int64 = OperatingSystems__s_getInstance_0()
            _ = l_operatingSystems
            if (jexc != 0) {
    break
    }
            var l_osName int64 = jm_getName_0(SystemProperties__s_getInstance_0())
            _ = l_osName
            if (jexc != 0) {
    break
    }
            var l_operatingSystemInterface int64 = 0
            _ = l_operatingSystemInterface
            if jt(jb(jm_compareTo_1__hS(l_osName, jgetf_LINUX(l_operatingSystems)) == 0)) {
                l_operatingSystemInterface = LinuxOS__new_0()
                if (jexc != 0) {
    break
    }
            } else {
                if jt(jm_isUnknownSpecificOSAllowed_0(l_operatingSystems)) {
                    l_operatingSystemInterface = LinuxOS__new_0()
                    if (jexc != 0) {
    break
    }
                } else {
                    jthrow(Exception__new_1(jr_concat(jr_literal(&jls_da20f7515ea7, "Specific Linux OS Not Supported: "), l_osName)))
                    if (jexc != 0) {
    break
    }
                }
            }
            return l_operatingSystemInterface
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
                var l_commonStrings int64 = CommonStrings__s_getInstance_0()
                _ = l_commonStrings
                if (jexc != 0) {
    return 0
    }
                jm_put_4__hSOSU(LinuxOperatingSystemFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_da20f7515ea7 int64 = 0

