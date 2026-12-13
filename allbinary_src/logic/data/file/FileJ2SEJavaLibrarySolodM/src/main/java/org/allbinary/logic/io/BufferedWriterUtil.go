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
// jpackage org.allbinary.logic.io

// jclass BufferedWriterUtil extends Object
// jfield BufferedWriterUtil logUtil commonStrings commonLabels REMOVING_OLD
var BufferedWriterUtil__sinit int64 = 0
var BufferedWriterUtil__sv_instance int64 = 0
func BufferedWriterUtil__sget_instance() int64 {
    BufferedWriterUtil__clinit()
    return BufferedWriterUtil__sv_instance
    return 0
}
func BufferedWriterUtil__sset_instance(v int64) int64 {
    BufferedWriterUtil__clinit()
    BufferedWriterUtil__sv_instance = v
    return v
    return 0
}
func BufferedWriterUtil__clinit() int64 {
    if (BufferedWriterUtil__sinit != 0) {
        return 0
    }
    BufferedWriterUtil__sinit = 1
    Object__clinit()
    BufferedWriterUtil__sv_instance = BufferedWriterUtil__new_0()
    return 0
    return 0
}
func BufferedWriterUtil__initFields(this int64) int64 {
    BufferedWriterUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BufferedWriterUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BufferedWriterUtil__uset_commonLabels(this, CommonLabels__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BufferedWriterUtil__uset_REMOVING_OLD(this, jr_literal(&jls_14f4bc50a578, "Remove old for overwriting: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BufferedWriterUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BufferedWriterUtil__initFields(this)
    return 0
}
func BufferedWriterUtil__new_0() int64 {
    BufferedWriterUtil__clinit()
    var this int64 = jnew(jcid_BufferedWriterUtil, jsize_BufferedWriterUtil)
    _ = this
    BufferedWriterUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BufferedWriterUtil__s_getInstance_0() int64 {
    BufferedWriterUtil__clinit()
        return BufferedWriterUtil__sget_instance()
    return 0
    return 0
}
func BufferedWriterUtil__m_overwrite_2__pSS(this int64, p_path int64, p_data int64) int64 {
    var l_path int64 = p_path
    _ = l_path
    var l_data int64 = p_data
    _ = l_data
        var l_abFile int64 = AbFile__s_createAbFile_1__hS(l_path)
        _ = l_abFile
        if (jexc != 0) {
    return 0
    }
        if jt(jm_exists_0(l_abFile)) {
            jm_putF_3__hSOS(BufferedWriterUtil__uget_logUtil(this), jr_concat(BufferedWriterUtil__uget_REMOVING_OLD(this), l_path), this, jgetf_CREATE(BufferedWriterUtil__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            jm_delete_0(l_abFile)
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_name int64 = jm_removeNameFromPath_1__hS(AbPathData__s_getInstance_0(), l_path)
            _ = l_name
            if (jexc != 0) {
    return 0
    }
            var l_abFileDirectory int64 = AbFile__s_createAbFile_1__hS(l_name)
            _ = l_abFileDirectory
            if (jexc != 0) {
    return 0
    }
            if jt(jm_exists_0(l_abFileDirectory)) {
            } else {
                var l_stringBuilder int64 = StringMaker__new_0()
                _ = l_stringBuilder
                if (jexc != 0) {
    return 0
    }
                jm_putF_3__hSOS(BufferedWriterUtil__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuilder, jgetf_CREATE(BufferedWriterUtil__uget_commonStrings(this))), jgetf_COLON_SEP(BufferedWriterUtil__uget_commonLabels(this))), l_name)), this, jgetf_CREATE(BufferedWriterUtil__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                var l_result int64 = jm_mkdirs_0(l_abFileDirectory)
                _ = l_result
                if (jexc != 0) {
    return 0
    }
                jm_delete_2__hII(l_stringBuilder, 0, jm_length_0(l_stringBuilder))
                if (jexc != 0) {
    return 0
    }
                jm_putF_3__hSOS(BufferedWriterUtil__uget_logUtil(this), jm_toString_0(jm_appendboolean_1__hZ(jm_append_1__hS(l_stringBuilder, jgetf_RESULT_(BufferedWriterUtil__uget_commonLabels(this))), l_result)), this, jgetf_CREATE(BufferedWriterUtil__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
            }
        }
        jm_write_2__hOS__xAbFile_String(this, l_abFile, l_data)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BufferedWriterUtil__m_overwrite_2__pOS(this int64, p_abFile int64, p_data int64) int64 {
    var l_abFile int64 = p_abFile
    _ = l_abFile
    var l_data int64 = p_data
    _ = l_data
        if jt(jm_exists_0(l_abFile)) {
            jm_putF_3__hSOS(BufferedWriterUtil__uget_logUtil(this), jr_concat(BufferedWriterUtil__uget_REMOVING_OLD(this), jm_getPath_0(l_abFile)), this, jgetf_CREATE(BufferedWriterUtil__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            jm_delete_0(l_abFile)
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_name int64 = jm_removeNameFromPath_1__hS(AbPathData__s_getInstance_0(), jm_getAbsolutePath_0(l_abFile))
            _ = l_name
            if (jexc != 0) {
    return 0
    }
            var l_abFileDirectory int64 = AbFile__s_createAbFile_1__hS(l_name)
            _ = l_abFileDirectory
            if (jexc != 0) {
    return 0
    }
            if jt(jm_exists_0(l_abFileDirectory)) {
            } else {
                var l_stringBuilder int64 = StringMaker__new_0()
                _ = l_stringBuilder
                if (jexc != 0) {
    return 0
    }
                jm_putF_3__hSOS(BufferedWriterUtil__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuilder, jgetf_CREATE(BufferedWriterUtil__uget_commonStrings(this))), jgetf_COLON_SEP(BufferedWriterUtil__uget_commonLabels(this))), l_name)), this, jgetf_CREATE(BufferedWriterUtil__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                var l_result int64 = jm_mkdirs_0(l_abFileDirectory)
                _ = l_result
                if (jexc != 0) {
    return 0
    }
                jm_delete_2__hII(l_stringBuilder, 0, jm_length_0(l_stringBuilder))
                if (jexc != 0) {
    return 0
    }
                jm_putF_3__hSOS(BufferedWriterUtil__uget_logUtil(this), jm_toString_0(jm_appendboolean_1__hZ(jm_append_1__hS(l_stringBuilder, jgetf_RESULT_(BufferedWriterUtil__uget_commonLabels(this))), l_result)), this, jgetf_CREATE(BufferedWriterUtil__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
            }
        }
        jm_write_2__hOS__xAbFile_String(this, l_abFile, l_data)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BufferedWriterUtil__m_write_2__pOS(this int64, p_abFile int64, p_data int64) int64 {
    var l_abFile int64 = p_abFile
    _ = l_abFile
    var l_data int64 = p_data
    _ = l_data
        var l_fileOut int64 = BufferedWriter__new_1(FileWriter__new_1(AbFileNativeUtil__s_get_1__hO__xAbFile(l_abFile)))
        _ = l_fileOut
        if (jexc != 0) {
    return 0
    }
        jm_write_3__hSII(l_fileOut, l_data, 0, jm_length_0(l_data))
        if (jexc != 0) {
    return 0
    }
        jm_newLine_0(l_fileOut)
        if (jexc != 0) {
    return 0
    }
        jm_flush_0(l_fileOut)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_14f4bc50a578 int64 = 0

