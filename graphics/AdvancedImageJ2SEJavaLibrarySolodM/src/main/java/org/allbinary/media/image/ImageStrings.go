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
// jpackage org.allbinary.media.image
// jclass ImageStrings extends Object
// jfield ImageStrings PNG PNG_EXTENSION
var ImageStrings__sinit int64 = 0
var ImageStrings__sv_instance int64 = 0
func ImageStrings__sget_instance() int64 {
	ImageStrings__clinit()
	return ImageStrings__sv_instance
	return 0
}
func ImageStrings__sset_instance(v int64) int64 {
	ImageStrings__clinit()
	ImageStrings__sv_instance = v
	return v
	return 0
}
func ImageStrings__clinit() int64 {
	if (ImageStrings__sinit != 0) {
		return 0
	}
	ImageStrings__sinit = 1
	Object__clinit()
	ImageStrings__sv_instance = ImageStrings__new_0()
	return 0
	return 0
}
func ImageStrings__initFields(this int64) int64 {
	ImageStrings__uset_PNG(this, jr_literal(&jls_679a4797adb1, "PNG"))
	if (jexc != 0) {
		return 0
	}
	ImageStrings__uset_PNG_EXTENSION(this, jr_literal(&jls_e8163c1c2261, ".png"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ImageStrings__initFields(this)
	return 0
}
func ImageStrings__new_0() int64 {
	ImageStrings__clinit()
	var this int64 = jnew(jcid_ImageStrings, jsize_ImageStrings)
	_ = this
	ImageStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageStrings__s_getInstance_0() int64 {
	ImageStrings__clinit()
	return ImageStrings__sget_instance()
	return 0
	return 0
}
var jls_679a4797adb1 int64 = 0
var jls_e8163c1c2261 int64 = 0

