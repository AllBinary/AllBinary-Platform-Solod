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
// jpackage org.allbinary.logic.visual.media
// jclass MediaData extends Object
// jfield MediaData name type extension
var MediaData__sinit int64 = 0
var MediaData__sv_hashMap int64 = 0
func MediaData__sget_hashMap() int64 {
	MediaData__clinit()
	return MediaData__sv_hashMap
	return 0
}
func MediaData__sset_hashMap(v int64) int64 {
	MediaData__clinit()
	MediaData__sv_hashMap = v
	return v
	return 0
}
func MediaData__clinit() int64 {
	if (MediaData__sinit != 0) {
		return 0
	}
	MediaData__sinit = 1
	Object__clinit()
	MediaData__sv_hashMap = jm_createHashMap_0(StdUtil__s_getInstance_0())
	return 0
	return 0
}
func MediaData__initFields(this int64) int64 {
	return 0
	return 0
}
func MediaData__init_1(this int64, p_a_Name int64) int64 {
	var l_a_Name int64 = p_a_Name
	_ = l_a_Name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MediaData__initFields(this)
	MediaData__uset_name(this, l_a_Name)
	MediaData__uset_extension(this, jr_concat(jr_literal(&jls_9d9b854aaf42, "."), MediaData__uget_name(this)))
	MediaData__uset_type(this, jgetf_NOT_RESIZABLE_MEDIA(MediaTypeData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(MediaData__sget_hashMap(), l_a_Name, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MediaData__new_1(p_a_Name int64) int64 {
	MediaData__clinit()
	var this int64 = jnew(jcid_MediaData, jsize_MediaData)
	_ = this
	MediaData__init_1(this, p_a_Name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MediaData__m_getName_0(this int64) int64 {
	return MediaData__uget_name(this)
	return 0
	return 0
}
func MediaData__m_getType_0(this int64) int64 {
	return MediaData__uget_type(this)
	return 0
	return 0
}
func MediaData__m_getExtension_0(this int64) int64 {
	return MediaData__uget_extension(this)
	return 0
	return 0
}
func MediaData__m_isConvertableTo_1__pO(this int64, p_mediaData int64) int64 {
	var l_mediaData int64 = p_mediaData
	_ = l_mediaData
	if jt(jb((jt(jb((this == jgetf_GIF(MediaDataFactory__s_getInstance_0())))) && jt(jb((l_mediaData == jgetf_JPG(MediaDataFactory__s_getInstance_0()))))))) {
		return 1
	}
	return 0
	return 0
	return 0
}
func MediaData__m_toString_0(this int64) int64 {
	return jm_getName_0(this)
	return 0
	return 0
}
func MediaData__s_get_1__pS(p_a_Name int64) int64 {
	MediaData__clinit()
	var l_a_Name int64 = p_a_Name
	_ = l_a_Name
	var l_mediaData int64 = jm_get_1__hS(MediaData__sget_hashMap(), l_a_Name)
	_ = l_mediaData
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_mediaData != 0))) {
		return l_mediaData
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_480c66dad4c0, "No Such MediaData")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func MediaData__s_getDefault_0() int64 {
	MediaData__clinit()
	return jgetf_JPG(MediaDataFactory__s_getInstance_0())
	return 0
	return 0
}
func MediaData__s_toHashMap_0() int64 {
	MediaData__clinit()
	return MediaData__sget_hashMap()
	return 0
	return 0
}
var jls_9d9b854aaf42 int64 = 0
var jls_480c66dad4c0 int64 = 0

