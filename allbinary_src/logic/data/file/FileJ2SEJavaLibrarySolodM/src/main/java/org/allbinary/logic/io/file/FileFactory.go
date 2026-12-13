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
// jpackage org.allbinary.logic.io.file

// jclass FileFactory extends Object
var FileFactory__sinit int64 = 0
var FileFactory__sv_instance int64 = 0
func FileFactory__sget_instance() int64 {
    FileFactory__clinit()
    return FileFactory__sv_instance
    return 0
}
func FileFactory__sset_instance(v int64) int64 {
    FileFactory__clinit()
    FileFactory__sv_instance = v
    return v
    return 0
}
func FileFactory__clinit() int64 {
    if (FileFactory__sinit != 0) {
        return 0
    }
    FileFactory__sinit = 1
    Object__clinit()
    FileFactory__sv_instance = FileFactory__new_0()
    return 0
    return 0
}
func FileFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func FileFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return FileFactory__initFields(this)
    return 0
}
func FileFactory__new_0() int64 {
    FileFactory__clinit()
    var this int64 = jnew(jcid_FileFactory, jsize_FileFactory)
    _ = this
    FileFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FileFactory__s_getInstance_0() int64 {
    FileFactory__clinit()
        return FileFactory__sget_instance()
    return 0
    return 0
}
func FileFactory__m_getInstance_1__pS(this int64, p_filePath int64) int64 {
    var l_filePath int64 = p_filePath
    _ = l_filePath
        return AbFile__s_createAbFileFromRawPath_1__hS(l_filePath)
    return 0
    return 0
}
func FileFactory__m_getInstance_2__pOS(this int64, p_file int64, p_childFilePath int64) int64 {
    var l_file int64 = p_file
    _ = l_file
    var l_childFilePath int64 = p_childFilePath
    _ = l_childFilePath
        return AbFile__s_createAbFileWithChild_2__hOS__xAbFile_String(l_file, l_childFilePath)
    return 0
    return 0
}
func FileFactory__m_isFile_1__pS(this int64, p_path int64) int64 {
    var l_path int64 = p_path
    _ = l_path
        var l_file int64 = AbFile__s_createAbFile_1__hS(l_path)
        _ = l_file
        if (jexc != 0) {
    return 0
    }
        if jt(jm_exists_0(l_file)) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}

