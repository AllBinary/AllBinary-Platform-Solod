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
// jpackage org.allbinary.logic.io.path

// jclass AbPathData extends Object
// jfield AbPathData EXTENSION_SEP SEPARATORCHAR SEPARATOR
var AbPathData__sinit int64 = 0
var AbPathData__sv_instance int64 = 0
func AbPathData__sget_instance() int64 {
    AbPathData__clinit()
    return AbPathData__sv_instance
    return 0
}
func AbPathData__sset_instance(v int64) int64 {
    AbPathData__clinit()
    AbPathData__sv_instance = v
    return v
    return 0
}
func AbPathData__clinit() int64 {
    if (AbPathData__sinit != 0) {
        return 0
    }
    AbPathData__sinit = 1
    Object__clinit()
    AbPathData__sv_instance = AbPathData__new_0()
    return 0
    return 0
}
func AbPathData__initFields(this int64) int64 {
    AbPathData__uset_EXTENSION_SEP(this, jgetf_PERIOD(CommonSeps__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    AbPathData__uset_SEPARATORCHAR(this, 47)
    if (jexc != 0) {
        return 0
    }
    AbPathData__uset_SEPARATOR(this, jgetf_FORWARD_SLASH(CommonSeps__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AbPathData__s_getInstance_0() int64 {
    AbPathData__clinit()
        return AbPathData__sget_instance()
    return 0
    return 0
}
func AbPathData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AbPathData__initFields(this)
    return 0
    return 0
}
func AbPathData__new_0() int64 {
    AbPathData__clinit()
    var this int64 = jnew(jcid_AbPathData, jsize_AbPathData)
    _ = this
    AbPathData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AbPathData__m_getExtensionIndex_1__pS(this int64, p_filePath int64) int64 {
    var l_filePath int64 = p_filePath
    _ = l_filePath
        var l_indexOfFileExtensionDelmiter int64 = jm_lastIndexOf_1__hS(l_filePath, AbPathData__uget_EXTENSION_SEP(this))
        _ = l_indexOfFileExtensionDelmiter
        if (jexc != 0) {
    return 0
    }
        var l_indexOfLatDelimiter int64 = String__m_lastIndexOfChar_1(l_filePath, AbPathData__uget_SEPARATORCHAR(this))
        _ = l_indexOfLatDelimiter
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_indexOfFileExtensionDelmiter < 0)) {
            return (-1)
        }
        if jt(jb(l_indexOfFileExtensionDelmiter < l_indexOfLatDelimiter)) {
            return (-1)
        }
        return l_indexOfFileExtensionDelmiter
    return 0
    return 0
}
func AbPathData__m_getExtensionWithDot_1__pS(this int64, p_filePath int64) int64 {
    var l_filePath int64 = p_filePath
    _ = l_filePath
        var l_indexOfFileExtensionDelmiter int64 = jm_getExtensionIndex_1__hS(this, l_filePath)
        _ = l_indexOfFileExtensionDelmiter
        if (jexc != 0) {
    return 0
    }
        var l_extension int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        _ = l_extension
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_indexOfFileExtensionDelmiter >= 0)) {
            l_extension = jm_substring_1__hI(l_filePath, l_indexOfFileExtensionDelmiter)
            if (jexc != 0) {
    return 0
    }
        }
        return l_extension
    return 0
    return 0
}
func AbPathData__m_getExtension_1__pS(this int64, p_filePath int64) int64 {
    var l_filePath int64 = p_filePath
    _ = l_filePath
        var l_indexOfFileExtensionDelmiter int64 = jm_getExtensionIndex_1__hS(this, l_filePath)
        _ = l_indexOfFileExtensionDelmiter
        if (jexc != 0) {
    return 0
    }
        var l_extension int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        _ = l_extension
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_indexOfFileExtensionDelmiter >= 0)) {
            l_extension = jm_substring_1__hI(l_filePath, ji(l_indexOfFileExtensionDelmiter + 1))
            if (jexc != 0) {
    return 0
    }
        }
        return l_extension
    return 0
    return 0
}
func AbPathData__m_getNameFromPath_1__pS(this int64, p_path int64) int64 {
    var l_path int64 = p_path
    _ = l_path
        var l_endIndex int64 = String__m_lastIndexOfChar_1(l_path, AbPathData__uget_SEPARATORCHAR(this))
        _ = l_endIndex
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_endIndex < 0)) {
            l_endIndex = jm_lastIndexOf_1__hU(l_path, jgetf_SEPARATORCHAR(FilePathData__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(l_endIndex < 0)) {
            return l_path
        }
        if jt(jb(jm_length_0(l_path) == ji(l_endIndex + 1))) {
            var l_categoryName int64 = jm_substring_2__hII(l_path, 0, l_endIndex)
            _ = l_categoryName
            if (jexc != 0) {
    return 0
    }
            return jm_getNameFromPath_1__hS(this, l_categoryName)
        } else {
            var l_categoryName int64 = jm_substring_1__hI(l_path, ji(l_endIndex + 1))
            _ = l_categoryName
            if (jexc != 0) {
    return 0
    }
            return l_categoryName
        }
    return 0
    return 0
}
func AbPathData__m_removeNameFromPath_1__pS(this int64, p_path int64) int64 {
    var l_path int64 = p_path
    _ = l_path
        var l_endIndex int64 = String__m_lastIndexOfChar_1(l_path, AbPathData__uget_SEPARATORCHAR(this))
        _ = l_endIndex
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_endIndex < 0)) {
            l_endIndex = jm_lastIndexOf_1__hU(l_path, jgetf_SEPARATORCHAR(FilePathData__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(l_endIndex < 0)) {
            return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        }
        if jt(jb(jm_length_0(l_path) == ji(l_endIndex + 1))) {
            return jm_removeNameFromPath_1__hS(this, jm_substring_2__hII(l_path, 0, ji(l_endIndex - 1)))
        } else {
            var l_pathWithoutName int64 = jm_substring_2__hII(l_path, 0, l_endIndex)
            _ = l_pathWithoutName
            if (jexc != 0) {
    return 0
    }
            return l_pathWithoutName
        }
    return 0
    return 0
}

