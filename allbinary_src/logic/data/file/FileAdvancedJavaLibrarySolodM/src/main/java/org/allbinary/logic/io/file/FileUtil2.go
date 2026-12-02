//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.logic.io.file
// jclass FileUtil2 extends Object
// jfield FileUtil2 logUtil commonStrings streamUtil
var FileUtil2__sinit int64 = 0
var FileUtil2__sv_instance int64 = 0
func FileUtil2__sget_instance() int64 {
	FileUtil2__clinit()
	return FileUtil2__sv_instance
	return 0
}
func FileUtil2__sset_instance(v int64) int64 {
	FileUtil2__clinit()
	FileUtil2__sv_instance = v
	return v
	return 0
}
func FileUtil2__clinit() int64 {
	if (FileUtil2__sinit != 0) {
		return 0
	}
	FileUtil2__sinit = 1
	Object__clinit()
	FileUtil2__sv_instance = FileUtil2__new_0()
	return 0
	return 0
}
func FileUtil2__initFields(this int64) int64 {
	FileUtil2__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	FileUtil2__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	FileUtil2__uset_streamUtil(this, StreamUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil2__s_getInstance_0() int64 {
	FileUtil2__clinit()
	return FileUtil2__sget_instance()
	return 0
	return 0
}
func FileUtil2__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FileUtil2__initFields(this)
	return 0
	return 0
}
func FileUtil2__new_0() int64 {
	FileUtil2__clinit()
	var this int64 = jnew(jcid_FileUtil2, jsize_FileUtil2)
	_ = this
	FileUtil2__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileUtil2__m_loadFileAsList_3__pOIA(this int64, p_file int64, p_max int64, p_byteArray1 int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_max int64 = p_max
	_ = l_max
	var l_byteArray1 int64 = p_byteArray1
	_ = l_byteArray1
	var l_inputStream int64 = 0
	_ = l_inputStream
	for {
		l_inputStream = AbFileInputStream__s_createFromAbFile_1__hO(l_file)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(FileUtil2__uget_logUtil(this), jgetf_EXCEPTION(FileUtil2__uget_commonStrings(this)), this, jgetf_ADD(FileUtil2__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_loadFileAsList_3__hOIA(SimpleFileUtil__s_getInstance_0(), l_inputStream, l_max, l_byteArray1)
	return 0
	return 0
}

