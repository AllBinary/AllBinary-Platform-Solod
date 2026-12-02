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
// jpackage org.allbinary.logic.visual.transform.info
// jclass CustomTransformInfo extends TransformInfo implements TransformInfoInterface
var CustomTransformInfo__sinit int64 = 0
func CustomTransformInfo__clinit() int64 {
	if (CustomTransformInfo__sinit != 0) {
		return 0
	}
	CustomTransformInfo__sinit = 1
	TransformInfo__clinit()
	return 0
	return 0
}
func CustomTransformInfo__initFields(this int64) int64 {
	return 0
	return 0
}
func CustomTransformInfo__init_8(this int64, p_outputTypeName int64, p_inputOutputTypeName int64, p_inputOutputTypeFile int64, p_name int64, p_objectFileName int64, p_objectConfigFileName int64, p_templateFileName int64, p_dataFileName int64) int64 {
	var l_outputTypeName int64 = p_outputTypeName
	_ = l_outputTypeName
	var l_inputOutputTypeName int64 = p_inputOutputTypeName
	_ = l_inputOutputTypeName
	var l_inputOutputTypeFile int64 = p_inputOutputTypeFile
	_ = l_inputOutputTypeFile
	var l_name int64 = p_name
	_ = l_name
	var l_objectFileName int64 = p_objectFileName
	_ = l_objectFileName
	var l_objectConfigFileName int64 = p_objectConfigFileName
	_ = l_objectConfigFileName
	var l_templateFileName int64 = p_templateFileName
	_ = l_templateFileName
	var l_dataFileName int64 = p_dataFileName
	_ = l_dataFileName
	TransformInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomTransformInfo__initFields(this)
	return 0
	return 0
}
func CustomTransformInfo__new_8(p_outputTypeName int64, p_inputOutputTypeName int64, p_inputOutputTypeFile int64, p_name int64, p_objectFileName int64, p_objectConfigFileName int64, p_templateFileName int64, p_dataFileName int64) int64 {
	CustomTransformInfo__clinit()
	var this int64 = jnew(jcid_CustomTransformInfo, jsize_CustomTransformInfo)
	_ = this
	CustomTransformInfo__init_8(this, p_outputTypeName, p_inputOutputTypeName, p_inputOutputTypeFile, p_name, p_objectFileName, p_objectConfigFileName, p_templateFileName, p_dataFileName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

