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
// jpackage org.allbinary.logic.communication.http.file.upload
// jclass FileUploadData extends Object
// jfield FileUploadData FILE UPLOAD_TO_FILE_PATH FILE_DATA
var FileUploadData__sinit int64 = 0
var FileUploadData__sv_instance int64 = 0
func FileUploadData__sget_instance() int64 {
	FileUploadData__clinit()
	return FileUploadData__sv_instance
	return 0
}
func FileUploadData__sset_instance(v int64) int64 {
	FileUploadData__clinit()
	FileUploadData__sv_instance = v
	return v
	return 0
}
func FileUploadData__clinit() int64 {
	if (FileUploadData__sinit != 0) {
		return 0
	}
	FileUploadData__sinit = 1
	Object__clinit()
	FileUploadData__sv_instance = FileUploadData__new_0()
	return 0
	return 0
}
func FileUploadData__initFields(this int64) int64 {
	FileUploadData__uset_FILE(this, jr_literal(&jls_04c6cf7946ac, "download_file_permissions.xml"))
	if (jexc != 0) {
		return 0
	}
	FileUploadData__uset_UPLOAD_TO_FILE_PATH(this, jr_literal(&jls_563a5d506876, "FILE_UPLOAD_UPLOAD_TO_FILE_PATH"))
	if (jexc != 0) {
		return 0
	}
	FileUploadData__uset_FILE_DATA(this, jr_literal(&jls_ac7c4550e426, "FILE_UPLOAD_FILE_DATA"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUploadData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return FileUploadData__initFields(this)
	return 0
}
func FileUploadData__new_0() int64 {
	FileUploadData__clinit()
	var this int64 = jnew(jcid_FileUploadData, jsize_FileUploadData)
	_ = this
	FileUploadData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileUploadData__s_getInstance_0() int64 {
	FileUploadData__clinit()
	return FileUploadData__sget_instance()
	return 0
	return 0
}
var jls_04c6cf7946ac int64 = 0
var jls_563a5d506876 int64 = 0
var jls_ac7c4550e426 int64 = 0

