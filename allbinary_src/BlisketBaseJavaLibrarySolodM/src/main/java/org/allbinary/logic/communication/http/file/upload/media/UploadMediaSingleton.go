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
// jpackage org.allbinary.logic.communication.http.file.upload.media
// jclass UploadMediaSingleton extends Object
// jfield UploadMediaSingleton logUtil commonStrings readerFileTypesHashMap writerFileTypesHashMap
var UploadMediaSingleton__sinit int64 = 0
var UploadMediaSingleton__sv_uploadMedia int64 = 0
func UploadMediaSingleton__sget_uploadMedia() int64 {
	UploadMediaSingleton__clinit()
	return UploadMediaSingleton__sv_uploadMedia
	return 0
}
func UploadMediaSingleton__sset_uploadMedia(v int64) int64 {
	UploadMediaSingleton__clinit()
	UploadMediaSingleton__sv_uploadMedia = v
	return v
	return 0
}
func UploadMediaSingleton__clinit() int64 {
	if (UploadMediaSingleton__sinit != 0) {
		return 0
	}
	UploadMediaSingleton__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UploadMediaSingleton__initFields(this int64) int64 {
	UploadMediaSingleton__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	UploadMediaSingleton__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UploadMediaSingleton__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UploadMediaSingleton__initFields(this)
	UploadMediaSingleton__uset_readerFileTypesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	UploadMediaSingleton__uset_writerFileTypesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = MediaData__s_toHashMap_0()
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(l_hashMap)
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	var l_mediaDataNameArray int64 = jm_toArray_0(l_set)
	_ = l_mediaDataNameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_mediaDataNameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70017 bool = true
		_ = jfirst_N70017
		for {
			if (!jfirst_N70017) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70017 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_mediaDataName int64 = jr_aget(l_mediaDataNameArray, l_index)
			_ = l_mediaDataName
			if (jexc != 0) {
				break
			}
			var l_mediaData int64 = jm_get_1__hS(l_hashMap, l_mediaDataName)
			_ = l_mediaData
			if (jexc != 0) {
				break
			}
			jm_put_2__hSS(UploadMediaSingleton__uget_readerFileTypesHashMap(this), jm_getName_0(l_mediaData), jm_getType_0(l_mediaData))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_mediaIOUtil int64 = MediaIOUtil__s_getInstance_0()
	_ = l_mediaIOUtil
	if (jexc != 0) {
		return 0
	}
	var l_RESIZABLE_MEDIA int64 = jgetf_RESIZABLE_MEDIA(MediaTypeData__s_getInstance_0())
	_ = l_RESIZABLE_MEDIA
	if (jexc != 0) {
		return 0
	}
	var l_readerFileTypes int64 = jm_getReaderFormatNames_0(l_mediaIOUtil)
	_ = l_readerFileTypes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70423 bool = true
		_ = jfirst_N70423
		for {
			if (!jfirst_N70423) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70423 = false
			if (!jt(jb((l_index < jr_alen(l_readerFileTypes))))) {
				break
			}
			jm_put_2__hSS(UploadMediaSingleton__uget_readerFileTypesHashMap(this), jr_aget(l_readerFileTypes, l_index), l_RESIZABLE_MEDIA)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_writerFileTypes int64 = jm_getWriterFormatNames_0(l_mediaIOUtil)
	_ = l_writerFileTypes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70611 bool = true
		_ = jfirst_N70611
		for {
			if (!jfirst_N70611) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70611 = false
			if (!jt(jb((l_index < jr_alen(l_writerFileTypes))))) {
				break
			}
			jm_put_2__hSS(UploadMediaSingleton__uget_writerFileTypesHashMap(this), jr_aget(l_writerFileTypes, l_index), l_RESIZABLE_MEDIA)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_568f7b6fa1aa, "Supported Media Readers: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(UploadMediaSingleton__uget_readerFileTypesHashMap(this)))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e53ad02d43e2, " Writers: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(UploadMediaSingleton__uget_writerFileTypesHashMap(this)))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(UploadMediaSingleton__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_CONSTRUCTOR(UploadMediaSingleton__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func UploadMediaSingleton__new_0() int64 {
	UploadMediaSingleton__clinit()
	var this int64 = jnew(jcid_UploadMediaSingleton, jsize_UploadMediaSingleton)
	_ = this
	UploadMediaSingleton__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UploadMediaSingleton__s_getInstance_0() int64 {
	UploadMediaSingleton__clinit()
	if jt(jb((UploadMediaSingleton__sget_uploadMedia() == 0))) {
		UploadMediaSingleton__sset_uploadMedia(UploadMediaSingleton__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return UploadMediaSingleton__sget_uploadMedia()
	return 0
	return 0
}
func UploadMediaSingleton__m_isReaderSupported_1__pS(this int64, p_mediaFileType int64) int64 {
	var l_mediaFileType int64 = p_mediaFileType
	_ = l_mediaFileType
	return jm_containsKey_1__hS(UploadMediaSingleton__uget_readerFileTypesHashMap(this), l_mediaFileType)
	return 0
	return 0
}
func UploadMediaSingleton__m_isWriterSupported_1__pS(this int64, p_mediaFileType int64) int64 {
	var l_mediaFileType int64 = p_mediaFileType
	_ = l_mediaFileType
	return jm_containsKey_1__hS(UploadMediaSingleton__uget_readerFileTypesHashMap(this), l_mediaFileType)
	return 0
	return 0
}
func UploadMediaSingleton__m_isSupported_1__pS(this int64, p_mediaFileType int64) int64 {
	var l_mediaFileType int64 = p_mediaFileType
	_ = l_mediaFileType
	return jb((jt(jm_isReaderSupported_1__hS(this, l_mediaFileType)) && jt(jm_isWriterSupported_1__hS(this, l_mediaFileType))))
	return 0
	return 0
}
func UploadMediaSingleton__m_isMedia_2__pSS(this int64, p_mediaFileType int64, p_aMediaType int64) int64 {
	var l_mediaFileType int64 = p_mediaFileType
	_ = l_mediaFileType
	var l_aMediaType int64 = p_aMediaType
	_ = l_aMediaType
	return jb((jt(jm_isReaderMedia_2__hSS(this, l_mediaFileType, l_aMediaType)) && jt(jm_isWriterMedia_2__hSS(this, l_mediaFileType, l_aMediaType))))
	return 0
	return 0
}
func UploadMediaSingleton__m_isReaderMedia_2__pSS(this int64, p_mediaFileType int64, p_aMediaType int64) int64 {
	var l_mediaFileType int64 = p_mediaFileType
	_ = l_mediaFileType
	var l_aMediaType int64 = p_aMediaType
	_ = l_aMediaType
	return jm_isMedia_3__hSSO(this, l_mediaFileType, l_aMediaType, UploadMediaSingleton__uget_readerFileTypesHashMap(this))
	return 0
	return 0
}
func UploadMediaSingleton__m_isWriterMedia_2__pSS(this int64, p_mediaFileType int64, p_aMediaType int64) int64 {
	var l_mediaFileType int64 = p_mediaFileType
	_ = l_mediaFileType
	var l_aMediaType int64 = p_aMediaType
	_ = l_aMediaType
	return jm_isMedia_3__hSSO(this, l_mediaFileType, l_aMediaType, UploadMediaSingleton__uget_writerFileTypesHashMap(this))
	return 0
	return 0
}
func UploadMediaSingleton__m_isMedia_3__pSSO(this int64, p_mediaFileType int64, p_aMediaType int64, p_hashMap int64) int64 {
	var l_mediaFileType int64 = p_mediaFileType
	_ = l_mediaFileType
	var l_aMediaType int64 = p_aMediaType
	_ = l_aMediaType
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	if jt(jm_containsKey_1__hS(l_hashMap, l_mediaFileType)) {
		var l_mediaType int64 = jm_get_1__hS(l_hashMap, l_mediaFileType)
		_ = l_mediaType
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jm_compareTo_1__hS(l_mediaType, l_aMediaType) == 0))) {
			return 1
		} else {
			return 0
		}
	} else {
		return 0
	}
	return 0
	return 0
}
var jls_568f7b6fa1aa int64 = 0
var jls_e53ad02d43e2 int64 = 0

