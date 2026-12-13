// 
// AllBinary Open License Version 1 
// Copyright (c) 2026 AllBinary 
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
// jpackage org.allbinary.logic.io.file

// jclass AbFileSystem extends Object
// jfield AbFileSystem logUtil commonStrings
var AbFileSystem__sinit int64 = 0
var AbFileSystem__sv_instance int64 = 0
func AbFileSystem__sget_instance() int64 {
    AbFileSystem__clinit()
    return AbFileSystem__sv_instance
    return 0
}
func AbFileSystem__sset_instance(v int64) int64 {
    AbFileSystem__clinit()
    AbFileSystem__sv_instance = v
    return v
    return 0
}
func AbFileSystem__clinit() int64 {
    if (AbFileSystem__sinit != 0) {
        return 0
    }
    AbFileSystem__sinit = 1
    Object__clinit()
    AbFileSystem__sv_instance = AbFileSystem__new_0()
    return 0
    return 0
}
func AbFileSystem__initFields(this int64) int64 {
    AbFileSystem__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AbFileSystem__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AbFileSystem__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AbFileSystem__initFields(this)
    return 0
}
func AbFileSystem__new_0() int64 {
    AbFileSystem__clinit()
    var this int64 = jnew(jcid_AbFileSystem, jsize_AbFileSystem)
    _ = this
    AbFileSystem__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AbFileSystem__s_getInstance_0() int64 {
    AbFileSystem__clinit()
        return AbFileSystem__sget_instance()
    return 0
    return 0
}
func AbFileSystem__m_isDirectoryOrFile_1__pS(this int64, p_path int64) int64 {
    var l_path int64 = p_path
    _ = l_path
        var l_file int64 = File__new_1(l_path)
        _ = l_file
        if (jexc != 0) {
    return 0
    }
        return jb(jt(jm_isDirectory_0(l_file)) || jt(jm_isFile_0(l_file)))
    return 0
    return 0
}
func AbFileSystem__m_isDirectory_1__pS(this int64, p_path int64) int64 {
    var l_path int64 = p_path
    _ = l_path
        return jm_isDirectory_0(File__new_1(l_path))
    return 0
    return 0
}
func AbFileSystem__m_getFilesAsStringArrayForPath_1__pS(this int64, p_currentDirPath int64) int64 {
    var l_currentDirPath int64 = p_currentDirPath
    _ = l_currentDirPath
        var l_file int64 = File__new_1(l_currentDirPath)
        _ = l_file
        if (jexc != 0) {
    return 0
    }
        if jt(jm_exists_0(l_file)) {
            return jm_list_0(l_file)
        } else {
            return jm_getArrayInstance_0(StringUtil__s_getInstance_0())
        }
    return 0
    return 0
}
func AbFileSystem__m_readAsString_1__pS(this int64, p_fileName int64) int64 {
    var l_fileName int64 = p_fileName
    _ = l_fileName
        var l_bytes int64 = jr_newArray(1000000)
        _ = l_bytes
        if (jexc != 0) {
    return 0
    }
        return jm_readAsString_2__hSA(this, l_fileName, l_bytes)
    return 0
    return 0
}
func AbFileSystem__m_readAsString_2__pSA(this int64, p_fileName int64, p_bytes int64) int64 {
    var l_fileName int64 = p_fileName
    _ = l_fileName
    var l_bytes int64 = p_bytes
    _ = l_bytes
        var l_closeable int64 = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
        _ = l_closeable
        if (jexc != 0) {
    return 0
    }
        for {
            var l_idFile int64 = FileInputStream__new_1(l_fileName)
            _ = l_idFile
            if (jexc != 0) {
    break
    }
            l_closeable = l_idFile
            var l_size int64 = jm_read_1__hA(l_idFile, l_bytes)
            _ = l_size
            if (jexc != 0) {
    break
    }
            if jt(jb(l_size > 0)) {
                return jr_newString3(l_bytes, 0, l_size)
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(AbFileSystem__uget_logUtil(this), jgetf_EXCEPTION(AbFileSystem__uget_commonStrings(this)), this, jr_literal(&jls_07c07a16653c, "readAsString"), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        {
            var jsave_N70581 int64 = jexc
_ = jsave_N70581
            jexc = 0
            jm_close_1__hO__xAny(this, l_closeable)
            if (jexc != 0) {
    return 0
    }
            if (jexc == 0) {
    jexc = jsave_N70581
    }
        }
        if (jexc != 0) {
    return 0
    }
        return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
    return 0
    return 0
}
func AbFileSystem__m_close_1__pO(this int64, p_closeable int64) int64 {
    var l_closeable int64 = p_closeable
    _ = l_closeable
        for {
            if jt(jb(l_closeable != 0)) {
                var l_inputStream int64 = (l_closeable)
                _ = l_inputStream
                jm_close_0(l_inputStream)
                if (jexc != 0) {
    break
    }
            }
            return 1
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(AbFileSystem__uget_logUtil(this), jgetf_EXCEPTION(AbFileSystem__uget_commonStrings(this)), this, jgetf_CLOSE(AbFileSystem__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
            return 0
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AbFileSystem__s_main_1__pA(p_args int64) int64 {
    AbFileSystem__clinit()
    var l_args int64 = p_args
    _ = l_args
        var l_isDirectory int64 = jm_isDirectory_1__hS(AbFileSystem__s_getInstance_0(), jr_literal(&jls_4279b7f9421d, "c:"))
        _ = l_isDirectory
        if (jexc != 0) {
    return 0
    }
        jr_println(jr_concat(jr_literal(&jls_a720423c1d15, "isDirectory: "), jr_strOfBool(l_isDirectory)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_07c07a16653c int64 = 0
var jls_4279b7f9421d int64 = 0
var jls_a720423c1d15 int64 = 0

