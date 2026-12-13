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

// jclass DataOutputStreamFactory extends Object
var DataOutputStreamFactory__sinit int64 = 0
var DataOutputStreamFactory__sv_instance int64 = 0
func DataOutputStreamFactory__sget_instance() int64 {
    DataOutputStreamFactory__clinit()
    return DataOutputStreamFactory__sv_instance
    return 0
}
func DataOutputStreamFactory__sset_instance(v int64) int64 {
    DataOutputStreamFactory__clinit()
    DataOutputStreamFactory__sv_instance = v
    return v
    return 0
}
func DataOutputStreamFactory__clinit() int64 {
    if (DataOutputStreamFactory__sinit != 0) {
        return 0
    }
    DataOutputStreamFactory__sinit = 1
    Object__clinit()
    DataOutputStreamFactory__sv_instance = DataOutputStreamFactory__new_0()
    return 0
    return 0
}
func DataOutputStreamFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func DataOutputStreamFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DataOutputStreamFactory__initFields(this)
    return 0
}
func DataOutputStreamFactory__new_0() int64 {
    DataOutputStreamFactory__clinit()
    var this int64 = jnew(jcid_DataOutputStreamFactory, jsize_DataOutputStreamFactory)
    _ = this
    DataOutputStreamFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DataOutputStreamFactory__s_getInstance_0() int64 {
    DataOutputStreamFactory__clinit()
        return DataOutputStreamFactory__sget_instance()
    return 0
    return 0
}
func DataOutputStreamFactory__m_getInstanceForAbFile_1__pO(this int64, p_file int64) int64 {
    var l_file int64 = p_file
    _ = l_file
        var l_idFileOutputStream int64 = AbFileOutputStream__s_createFromAbFile_1__hO__xAbFile(l_file)
        _ = l_idFileOutputStream
        if (jexc != 0) {
    return 0
    }
        var l_idOutData int64 = AbDataOutputStream__new_1(l_idFileOutputStream)
        _ = l_idOutData
        if (jexc != 0) {
    return 0
    }
        return l_idOutData
    return 0
    return 0
}
func DataOutputStreamFactory__m_getInstance_2__pSS(this int64, p_filePath int64, p_fileName int64) int64 {
    var l_filePath int64 = p_filePath
    _ = l_filePath
    var l_fileName int64 = p_fileName
    _ = l_fileName
        var l_fileStreamFactory int64 = FileStreamFactory__s_getInstance_0()
        _ = l_fileStreamFactory
        if (jexc != 0) {
    return 0
    }
        var l_fileOutputStream int64 = jm_getFileOutputStreamInstance_2__hSS(l_fileStreamFactory, l_filePath, l_fileName)
        _ = l_fileOutputStream
        if (jexc != 0) {
    return 0
    }
        var l_idOutData int64 = AbDataOutputStream__new_1(l_fileOutputStream)
        _ = l_idOutData
        if (jexc != 0) {
    return 0
    }
        return l_idOutData
    return 0
    return 0
}

