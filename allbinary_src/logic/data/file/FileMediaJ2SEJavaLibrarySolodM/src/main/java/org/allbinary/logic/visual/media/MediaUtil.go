// Generated Code Do Not Modify
// jpackage org.allbinary.logic.visual.media
// jclass MediaUtil extends Object
// jfield MediaUtil logUtil
var MediaUtil__sinit int64 = 0
var MediaUtil__sv_instance int64 = 0
func MediaUtil__sget_instance() int64 {
	MediaUtil__clinit()
	return MediaUtil__sv_instance
	return 0
}
func MediaUtil__sset_instance(v int64) int64 {
	MediaUtil__clinit()
	MediaUtil__sv_instance = v
	return v
	return 0
}
func MediaUtil__clinit() int64 {
	if (MediaUtil__sinit != 0) {
		return 0
	}
	MediaUtil__sinit = 1
	Object__clinit()
	MediaUtil__sv_instance = MediaUtil__new_0()
	return 0
	return 0
}
func MediaUtil__initFields(this int64) int64 {
	MediaUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MediaUtil__s_getInstance_0() int64 {
	MediaUtil__clinit()
	return MediaUtil__sget_instance()
	return 0
	return 0
}
func MediaUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MediaUtil__initFields(this)
	return 0
	return 0
}
func MediaUtil__new_0() int64 {
	MediaUtil__clinit()
	var this int64 = jnew(jcid_MediaUtil, jsize_MediaUtil)
	_ = this
	MediaUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MediaUtil__m_saveImageFile_6__pOSSOII(this int64, p_originalImageFile int64, p_newImageFileName int64, p_category int64, p_mediaData int64, p_newWidth int64, p_newHeight int64) int64 {
	var l_originalImageFile int64 = p_originalImageFile
	_ = l_originalImageFile
	var l_newImageFileName int64 = p_newImageFileName
	_ = l_newImageFileName
	var l_category int64 = p_category
	_ = l_category
	var l_mediaData int64 = p_mediaData
	_ = l_mediaData
	var l_newWidth int64 = p_newWidth
	_ = l_newWidth
	var l_newHeight int64 = p_newHeight
	_ = l_newHeight
	if jt(jb((jt(jb((l_originalImageFile == 0))) || jt(jnot(jm_isFile_0(l_originalImageFile)))))) {
		jthrow(Exception__new_1(jr_literal(&jls_9d4a166851a3, "Original Image File Does Not Exist.")))
		if (jexc != 0) {
			return 0
		}
	}
	var l_bufferedImage int64 = ImageIOUtil__s_read_1__hO(l_originalImageFile)
	_ = l_bufferedImage
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_bufferedImage == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_373f18135340, "Unable to find ImageReader for this file.")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_hashMap int64 = jm_getImageBufferPropertyHashMap_1__hO(this, l_bufferedImage)
		_ = l_hashMap
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(MediaUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_b6aad85a8774, "Image Properties: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_3b5952c75a16, "saveImageFile()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_imageFile int64 = AbFile__s_createAbFile_1__hS(jr_concat(l_category, l_newImageFileName))
	_ = l_imageFile
	if (jexc != 0) {
		return 0
	}
	jm_createNewFile_0(l_imageFile)
	if (jexc != 0) {
		return 0
	}
	var l_imageUtil int64 = ImageUtil__s_getInstance_0()
	_ = l_imageUtil
	if (jexc != 0) {
		return 0
	}
	var l_newBufferedImage int64 = jm_createBufferedImageForSave_3__hOII(l_imageUtil, l_bufferedImage, l_newWidth, l_newHeight)
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_isWritten int64 = ImageIOUtil__s_write_3__hOSO(l_newBufferedImage, jm_getName_0(l_mediaData), l_imageFile)
	_ = l_isWritten
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(l_isWritten)) {
		jthrow(Exception__new_1(jr_literal(&jls_61b79b51d641, "Unable to write.")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_commonLabels int64 = CommonLabels__s_getInstance_0()
		_ = l_commonLabels
		if (jexc != 0) {
			return 0
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ee72c428cbd9, "Get Path: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_originalImageFile))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_be7cc997af4f, "\x0aNewImageFileName: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_newImageFileName)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f27ef5dfdd32, "\x0aCategory: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_category)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_44c369fb9e4b, "\x0aSave File Type: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_getName_0(l_mediaData))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1a512545a62e, "\x0aNew")), jgetf_WIDTH_LABEL(l_commonLabels))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, l_newWidth)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1a512545a62e, "\x0aNew")), jgetf_HEIGHT_LABEL(l_commonLabels))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, l_newHeight)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9968558b5b72, "\x0aFile Length: "))
		if (jexc != 0) {
			return 0
		}
		jm_appendlong_1__hI(l_stringBuffer, jm_length_0(l_originalImageFile))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8a9382d87648, "\x0aNew File Length: "))
		if (jexc != 0) {
			return 0
		}
		jm_appendlong_1__hI(l_stringBuffer, jm_length_0(l_imageFile))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(MediaUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_3b5952c75a16, "saveImageFile()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func MediaUtil__s_getImageBufferPropertyHashMap_1__pO(p_bufferedImage int64) int64 {
	MediaUtil__clinit()
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_propertyStringArray int64 = jm_getPropertyNames_0(l_bufferedImage)
	_ = l_propertyStringArray
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_propertyStringArray != 0))) {
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N73765 bool = true
			_ = jfirst_N73765
			for {
				if (!jfirst_N73765) {
					l_index = ji((l_index + 1))
				}
				jfirst_N73765 = false
				if (!jt(jb((l_index < jr_alen(l_propertyStringArray))))) {
					break
				}
				var l_propertyObject int64 = jm_getProperty_1__hS(l_bufferedImage, jr_aget(l_propertyStringArray, l_index))
				_ = l_propertyObject
				if (jexc != 0) {
					break
				}
				jm_put_2__hSS(l_hashMap, jr_aget(l_propertyStringArray, l_index), jm_toString_0(l_propertyObject))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return l_hashMap
	return 0
	return 0
}
var jls_9d4a166851a3 int64 = 0
var jls_373f18135340 int64 = 0
var jls_b6aad85a8774 int64 = 0
var jls_3b5952c75a16 int64 = 0
var jls_61b79b51d641 int64 = 0
var jls_ee72c428cbd9 int64 = 0
var jls_be7cc997af4f int64 = 0
var jls_f27ef5dfdd32 int64 = 0
var jls_44c369fb9e4b int64 = 0
var jls_1a512545a62e int64 = 0
var jls_9968558b5b72 int64 = 0
var jls_8a9382d87648 int64 = 0

