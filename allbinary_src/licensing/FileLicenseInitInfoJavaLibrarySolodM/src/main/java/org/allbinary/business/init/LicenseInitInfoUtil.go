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
// jpackage org.allbinary.business.init

// jclass LicenseInitInfoUtil extends Object
// jfield LicenseInitInfoUtil logUtil stringUtil INITFILENAME ABOUT PRIVACY_POLICY filePath
var LicenseInitInfoUtil__sinit int64 = 0
var LicenseInitInfoUtil__sv_instance int64 = 0
func LicenseInitInfoUtil__sget_instance() int64 {
    LicenseInitInfoUtil__clinit()
    return LicenseInitInfoUtil__sv_instance
    return 0
}
func LicenseInitInfoUtil__sset_instance(v int64) int64 {
    LicenseInitInfoUtil__clinit()
    LicenseInitInfoUtil__sv_instance = v
    return v
    return 0
}
func LicenseInitInfoUtil__clinit() int64 {
    if (LicenseInitInfoUtil__sinit != 0) {
        return 0
    }
    LicenseInitInfoUtil__sinit = 1
    Object__clinit()
    LicenseInitInfoUtil__sv_instance = LicenseInitInfoUtil__new_0()
    return 0
    return 0
}
func LicenseInitInfoUtil__initFields(this int64) int64 {
    LicenseInitInfoUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__uset_stringUtil(this, StringUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__uset_INITFILENAME(this, jr_literal(&jls_f113791e5462, "licenseinitdata.dat"))
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__uset_ABOUT(this, jr_literal(&jls_246a9c311fac, "about"))
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__uset_PRIVACY_POLICY(this, jr_literal(&jls_39b13cb904a5, "privacy_policy"))
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__uset_filePath(this, jgetf_EMPTY_STRING(LicenseInitInfoUtil__uget_stringUtil(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LicenseInitInfoUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LicenseInitInfoUtil__initFields(this)
    return 0
}
func LicenseInitInfoUtil__new_0() int64 {
    LicenseInitInfoUtil__clinit()
    var this int64 = jnew(jcid_LicenseInitInfoUtil, jsize_LicenseInitInfoUtil)
    _ = this
    LicenseInitInfoUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LicenseInitInfoUtil__s_getInstance_0() int64 {
    LicenseInitInfoUtil__clinit()
        return LicenseInitInfoUtil__sget_instance()
    return 0
    return 0
}
func LicenseInitInfoUtil__m_setFilePath_1__pS(this int64, p_filePath int64) int64 {
    var l_filePath int64 = p_filePath
    _ = l_filePath
        LicenseInitInfoUtil__uset_filePath(this, l_filePath)
    return 0
    return 0
}
func LicenseInitInfoUtil__m_write_1__pO(this int64, p_initData int64) int64 {
    var l_initData int64 = p_initData
    _ = l_initData
        if jt(jb(LicenseInitInfoUtil__uget_filePath(this) == jgetf_EMPTY_STRING(LicenseInitInfoUtil__uget_stringUtil(this)))) {
            LicenseInitInfoUtil__uset_filePath(this, jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0())))
            if (jexc != 0) {
    return 0
    }
        }
        for {
            var l_tsUtil int64 = TsUtil__s_getInstance_0()
            _ = l_tsUtil
            if (jexc != 0) {
    break
    }
            var l_dataOutputStream int64 = jm_getInstance_2__hSS(DataOutputStreamFactory__s_getInstance_0(), LicenseInitInfoUtil__uget_filePath(this), LicenseInitInfoUtil__uget_INITFILENAME(this))
            _ = l_dataOutputStream
            if (jexc != 0) {
    break
    }
            var l_licenseIdCrypted int64 = jm_getByteArray_1__hU(l_tsUtil, jm_encrypt_1__hS(WeakCrypt__new_1(1), jm_getLicenseId_0(l_initData)))
            _ = l_licenseIdCrypted
            if (jexc != 0) {
    break
    }
            jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_licenseIdCrypted))
            if (jexc != 0) {
    break
    }
            var l_numberOfLicenseServers int64 = jm_getNumberOfServers_0(l_initData)
            _ = l_numberOfLicenseServers
            if (jexc != 0) {
    break
    }
            jm_writeInt_1__hI(l_dataOutputStream, l_numberOfLicenseServers)
            if (jexc != 0) {
    break
    }
            var l_licenseServerCrypted int64 = 0
            _ = l_licenseServerCrypted
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N71528 bool = true
_ = jfirst_N71528
                for {
                    if (!jfirst_N71528) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N71528 = false
                    if (!jt(jb(l_index < l_numberOfLicenseServers))) {
                        break
                    }
                l_licenseServerCrypted = jm_getByteArray_1__hU(l_tsUtil, jm_encrypt_1__hS(WeakCrypt__new_1(3), jm_getServer_1__hI(l_initData, l_index)))
                if (jexc != 0) {
    break
    }
                jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_licenseServerCrypted))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(LicenseInitInfoUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_8ea5d0009079, "Command Failed: "), LicenseInitInfoUtil__uget_INITFILENAME(this)), this, jr_literal(&jls_7bdea6580762, "write"), l_e)
            if (jexc != 0) {
    return 0
    }
            jm_delete_2__hSS(FileStreamFactory__s_getInstance_0(), LicenseInitInfoUtil__uget_filePath(this), LicenseInitInfoUtil__uget_INITFILENAME(this))
            if (jexc != 0) {
    return 0
    }
            jthrow(l_e)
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
func LicenseInitInfoUtil__m_read_0(this int64) int64 {
        return jm_readAgain_1__hI(this, 0)
    return 0
    return 0
}
func LicenseInitInfoUtil__m_readAgain_1__pI(this int64, p_initializeCounter int64) int64 {
    var l_initializeCounter int64 = p_initializeCounter
    _ = l_initializeCounter
        var l_METHOD_NAME int64 = jr_literal(&jls_11ede61917ae, "readAgain")
        _ = l_METHOD_NAME
        if jt(jb(LicenseInitInfoUtil__uget_filePath(this) == jgetf_EMPTY_STRING(LicenseInitInfoUtil__uget_stringUtil(this)))) {
            LicenseInitInfoUtil__uset_filePath(this, jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0())))
            if (jexc != 0) {
    return 0
    }
        }
        for {
            jm_putF_3__hSOS(LicenseInitInfoUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_f28be8474696, "LicenseInitInfo File: "), LicenseInitInfoUtil__uget_INITFILENAME(this)), this, l_METHOD_NAME)
            if (jexc != 0) {
    break
    }
            var l_fileStreamFactory int64 = FileStreamFactory__s_getInstance_0()
            _ = l_fileStreamFactory
            if (jexc != 0) {
    break
    }
            var l_iFile int64 = jm_getFileInputStreamInstance_2__hSS(l_fileStreamFactory, LicenseInitInfoUtil__uget_filePath(this), LicenseInitInfoUtil__uget_INITFILENAME(this))
            _ = l_iFile
            if (jexc != 0) {
    break
    }
            if jt(jb(l_iFile != 0)) {
                var l_iData int64 = AbDataInputStream__new_1(l_iFile)
                _ = l_iData
                if (jexc != 0) {
    break
    }
                var l_initInfo int64 = LicenseInitInfo__new_0()
                _ = l_initInfo
                if (jexc != 0) {
    break
    }
                var l_decodedByteArray int64 = DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData))
                _ = l_decodedByteArray
                if (jexc != 0) {
    break
    }
                var l_licenseIdDecoded int64 = jr_newString1(l_decodedByteArray)
                _ = l_licenseIdDecoded
                if (jexc != 0) {
    break
    }
                jm_setLicenseId_1__hU(l_initInfo, jm_decrypt_1__hS(WeakCrypt__new_1(1), l_licenseIdDecoded))
                if (jexc != 0) {
    break
    }
                var l_numberOfLicenseServers int64 = jm_readInt_0(l_iData)
                _ = l_numberOfLicenseServers
                if (jexc != 0) {
    break
    }
                var l_NEXT_FILE int64 = jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_NEXT(CommonLabels__s_getInstance_0())), jr_literal(&jls_eb99b87f8d16, " License Server From File: ")))
                _ = l_NEXT_FILE
                if (jexc != 0) {
    break
    }
                var l_licenseServerDecoded int64 = 0
                _ = l_licenseServerDecoded
                {
                    var l_index int64 = 0
                _ = l_index
                    var jfirst_N72911 bool = true
_ = jfirst_N72911
                    for {
                        if (!jfirst_N72911) {
                            l_index = ji(l_index + 1)
                        }
                        jfirst_N72911 = false
                        if (!jt(jb(l_index < l_numberOfLicenseServers))) {
                            break
                        }
                    l_decodedByteArray = DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData))
                    if (jexc != 0) {
    break
    }
                    l_licenseServerDecoded = jr_newString1(l_decodedByteArray)
                    if (jexc != 0) {
    break
    }
                    jm_setServer_2__hUI(l_initInfo, jm_decrypt_1__hS(WeakCrypt__new_1(3), l_licenseServerDecoded), l_index)
                    if (jexc != 0) {
    break
    }
                    jm_putF_3__hSOS(LicenseInitInfoUtil__uget_logUtil(this), jr_concat(l_NEXT_FILE, jm_getServer_1__hI(l_initInfo, l_index)), this, l_METHOD_NAME)
                    if (jexc != 0) {
    break
    }
                    }
                }
                if (jexc != 0) {
    break
    }
                return l_initInfo
            } else {
                jthrow(Exception__new_1(jr_concat(jr_literal(&jls_6ae9e42b70fc, "Could Not Load License InitInfo: "), LicenseInitInfoUtil__uget_INITFILENAME(this))))
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            for {
                jm_put_4__hSOSU(LicenseInitInfoUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_8ea5d0009079, "Command Failed: "), LicenseInitInfoUtil__uget_INITFILENAME(this)), this, l_METHOD_NAME, l_e)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e2 int64 = jexc
_ = l_e2
                jexc = 0
                jm_put_4__hSOSU(LicenseInitInfoUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_757d9079a7aa, "LicenseInitInfo Read Retry: "), LicenseInitInfoUtil__uget_INITFILENAME(this)), this, jr_literal(&jls_122b8989037e, "readAgain()"), l_e2)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
            jthrow(Exception__new_1(jr_concat(jr_literal(&jls_31b7a57559fc, "LicenseInitInfo Read Error: "), LicenseInitInfoUtil__uget_INITFILENAME(this))))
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
func LicenseInitInfoUtil__m_getFilePath_0(this int64) int64 {
        return LicenseInitInfoUtil__uget_filePath(this)
    return 0
    return 0
}
var jls_f113791e5462 int64 = 0
var jls_246a9c311fac int64 = 0
var jls_39b13cb904a5 int64 = 0
var jls_8ea5d0009079 int64 = 0
var jls_7bdea6580762 int64 = 0
var jls_11ede61917ae int64 = 0
var jls_f28be8474696 int64 = 0
var jls_eb99b87f8d16 int64 = 0
var jls_6ae9e42b70fc int64 = 0
var jls_757d9079a7aa int64 = 0
var jls_122b8989037e int64 = 0
var jls_31b7a57559fc int64 = 0

