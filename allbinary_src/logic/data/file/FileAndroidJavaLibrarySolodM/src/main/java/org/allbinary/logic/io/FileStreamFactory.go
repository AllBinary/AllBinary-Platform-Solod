//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.io
// jclass FileStreamFactory extends Object
// jfield FileStreamFactory context
var FileStreamFactory__sinit int64 = 0
var FileStreamFactory__sv_SINGLETON int64 = 0
func FileStreamFactory__sget_SINGLETON() int64 {
	FileStreamFactory__clinit()
	return FileStreamFactory__sv_SINGLETON
	return 0
}
func FileStreamFactory__sset_SINGLETON(v int64) int64 {
	FileStreamFactory__clinit()
	FileStreamFactory__sv_SINGLETON = v
	return v
	return 0
}
func FileStreamFactory__clinit() int64 {
	if (FileStreamFactory__sinit != 0) {
		return 0
	}
	FileStreamFactory__sinit = 1
	Object__clinit()
	FileStreamFactory__sv_SINGLETON = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
	return 0
	return 0
}
func FileStreamFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func FileStreamFactory__s_getInstance_0() int64 {
	FileStreamFactory__clinit()
	if jt(jb((FileStreamFactory__sget_SINGLETON() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())))) {
		FileStreamFactory__sset_SINGLETON(FileStreamFactory__new_1(jm_getContext_0(ResourceUtil__s_getInstance_0())))
		if (jexc != 0) {
			return 0
		}
	}
	return FileStreamFactory__sget_SINGLETON()
	return 0
	return 0
}
func FileStreamFactory__init_1(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FileStreamFactory__initFields(this)
	FileStreamFactory__uset_context(this, l_context)
	return 0
	return 0
}
func FileStreamFactory__new_1(p_context int64) int64 {
	FileStreamFactory__clinit()
	var this int64 = jnew(jcid_FileStreamFactory, jsize_FileStreamFactory)
	_ = this
	FileStreamFactory__init_1(this, p_context)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileStreamFactory__m_getFileInputStreamInstance_2__pSS(this int64, p_path int64, p_fileName int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_fileName int64 = p_fileName
	_ = l_fileName
	return AbFileInputStream__new_1(jm_openFileInput_1__hS(jm_getContext_0(this), l_fileName))
	return 0
	return 0
}
func FileStreamFactory__m_getFileOutputStreamInstance_2__pSS(this int64, p_path int64, p_fileName int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_fileName int64 = p_fileName
	_ = l_fileName
	var l_context int64 = jm_getContext_0(this)
	_ = l_context
	if (jexc != 0) {
		return 0
	}
	jm_deleteFile_1__hS(l_context, l_fileName)
	if (jexc != 0) {
		return 0
	}
	return AbFileOutputStream__new_1(jm_openFileOutput_2__hSI(l_context, l_fileName, 0))
	return 0
	return 0
}
func FileStreamFactory__m_delete_2__pSS(this int64, p_path int64, p_fileName int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_fileName int64 = p_fileName
	_ = l_fileName
	jm_deleteFile_1__hS(jm_getContext_0(this), l_fileName)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileStreamFactory__m_getContext_0(this int64) int64 {
	return FileStreamFactory__uget_context(this)
	return 0
	return 0
}

