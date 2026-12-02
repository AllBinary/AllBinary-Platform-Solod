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
// jpackage org.allbinary.media.image.comparison.motion
// jclass MotionRectanglesImageInputOutput extends Object implements ImageIOInterface
// jfield MotionRectanglesImageInputOutput logUtil NUMBER_OF_IMAGES
var MotionRectanglesImageInputOutput__sinit int64 = 0
func MotionRectanglesImageInputOutput__clinit() int64 {
	if (MotionRectanglesImageInputOutput__sinit != 0) {
		return 0
	}
	MotionRectanglesImageInputOutput__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MotionRectanglesImageInputOutput__initFields(this int64) int64 {
	MotionRectanglesImageInputOutput__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MotionRectanglesImageInputOutput__uset_NUMBER_OF_IMAGES(this, 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MotionRectanglesImageInputOutput__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MotionRectanglesImageInputOutput__initFields(this)
	return 0
	return 0
}
func MotionRectanglesImageInputOutput__new_0() int64 {
	MotionRectanglesImageInputOutput__clinit()
	var this int64 = jnew(jcid_MotionRectanglesImageInputOutput, jsize_MotionRectanglesImageInputOutput)
	_ = this
	MotionRectanglesImageInputOutput__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MotionRectanglesImageInputOutput__m_save_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_motionRectanglesResultsFrameCacheable int64 = jm_get_1__hO((AllMotionRectanglesResultsCacheSingleton__s_getInstance_0()), l_frame)
	_ = l_motionRectanglesResultsFrameCacheable
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_motionRectanglesResultsFrameCacheable != 0))) {
		var l_motionRectangles int64 = jm_getMotionRectangles_0(l_motionRectanglesResultsFrameCacheable)
		_ = l_motionRectangles
		if (jexc != 0) {
			return 0
		}
		jm_save_2__hOO(this, l_motionRectangles, l_frame)
		if (jexc != 0) {
			return 0
		}
		l_motionRectanglesResultsFrameCacheable = jm_get_1__hO((ConsolidatedMotionRectanglesResultsCacheSingleton__s_getInstance_0()), l_frame)
		if (jexc != 0) {
			return 0
		}
		l_motionRectangles = jm_getMotionRectangles_0(l_motionRectanglesResultsFrameCacheable)
		if (jexc != 0) {
			return 0
		}
		jm_save_2__hOO(this, l_motionRectangles, l_frame)
		if (jexc != 0) {
			return 0
		}
		l_motionRectanglesResultsFrameCacheable = jm_get_1__hO((ConstrainedMotionRectanglesResultsCacheSingleton__s_getInstance_0()), l_frame)
		if (jexc != 0) {
			return 0
		}
		l_motionRectangles = jm_getMotionRectangles_0(l_motionRectanglesResultsFrameCacheable)
		if (jexc != 0) {
			return 0
		}
		jm_save_2__hOO(this, l_motionRectangles, l_frame)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_putF_3__hSOS(MotionRectanglesImageInputOutput__uget_logUtil(this), jr_concat(jr_literal(&jls_009788772306, "No Motion Rectangle Results for Frame: "), jr_strOf(l_frame)), this, jgetf_SAVE(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func MotionRectanglesImageInputOutput__m_save_2__pOO(this int64, p_motionRectangles int64, p_frame int64) int64 {
	var l_motionRectangles int64 = p_motionRectangles
	_ = l_motionRectangles
	var l_frame int64 = p_frame
	_ = l_frame
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_filePathStringBuffer int64 = StringMaker__new_0()
	_ = l_filePathStringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer, ImageOutputData__sget_SAVE_PATH())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer, LongUtil__s_fillIn_1__hS(jm_toString_0(l_frame)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer, jr_literal(&jls_25d24bba75a0, "_"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer, jm_getName_0(l_motionRectangles))
	if (jexc != 0) {
		return 0
	}
	var l_filePathStringBuffer1 int64 = StringMaker__new_0()
	_ = l_filePathStringBuffer1
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer1, jm_toString_0(l_filePathStringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer1, jr_literal(&jls_9dfbb16a98d8, "_1"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer1, jm_getExtension_0(jgetf_JPG(MediaDataFactory__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	var l_filePathStringBuffer2 int64 = StringMaker__new_0()
	_ = l_filePathStringBuffer2
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer2, jm_toString_0(l_filePathStringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer2, jr_literal(&jls_2efb10d587d2, "_2"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer2, jm_getExtension_0(jgetf_JPG(MediaDataFactory__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	var l_filePathStringBuffer3 int64 = StringMaker__new_0()
	_ = l_filePathStringBuffer3
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer3, jm_toString_0(l_filePathStringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_filePathStringBuffer3, jm_getExtension_0(jgetf_JPG(MediaDataFactory__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(MotionRectanglesImageInputOutput__uget_logUtil(this), jr_concat(jr_literal(&jls_560c6f5f00e1, "Motion Image File Path 1: "), jm_toString_0(l_filePathStringBuffer1)), this, jgetf_SAVE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(MotionRectanglesImageInputOutput__uget_logUtil(this), jr_concat(jr_literal(&jls_aa34cc27a39d, "Motion Image File Path 2: "), jm_toString_0(l_filePathStringBuffer2)), this, jgetf_SAVE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(MotionRectanglesImageInputOutput__uget_logUtil(this), jr_concat(jr_literal(&jls_aa34cc27a39d, "Motion Image File Path 2: "), jm_toString_0(l_filePathStringBuffer3)), this, jgetf_SAVE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImageCacheables int64 = jr_newArray(MotionRectanglesImageInputOutput__uget_NUMBER_OF_IMAGES(this))
	_ = l_bufferedImageCacheables
	if (jexc != 0) {
		return 0
	}
	var l_imageComparisonInfo int64 = jm_getImageComparisonResult_0(l_motionRectangles)
	_ = l_imageComparisonInfo
	if (jexc != 0) {
		return 0
	}
	var l_originalBufferedImage int64 = jr_aget(jm_getBufferedImages_0(l_imageComparisonInfo), 0)
	_ = l_originalBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImageInfo int64 = BufferedImageInfoFactory__s_getInstance_3__hIIU(jgetf_imageWidth(l_imageComparisonInfo), jgetf_imageHeight(l_imageComparisonInfo), jm_getType_0(l_originalBufferedImage))
	_ = l_bufferedImageInfo
	if (jexc != 0) {
		return 0
	}
	var l_poolInterface int64 = BufferedImagePoolSingleton__s_getInstance_0()
	_ = l_poolInterface
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72815 bool = true
		_ = jfirst_N72815
		for {
			if (!jfirst_N72815) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72815 = false
			if (!jt(jb((l_index < MotionRectanglesImageInputOutput__uget_NUMBER_OF_IMAGES(this))))) {
				break
			}
			jr_aset(l_bufferedImageCacheables, l_index, jm_remove_1__hO(l_poolInterface, l_bufferedImageInfo))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_setData_1__hU(jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, 0)), jm_getData_0(jr_aget(jm_getBufferedImages_0(l_imageComparisonInfo), 1)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((MotionRectanglesImageInputOutput__uget_NUMBER_OF_IMAGES(this) > 1))) {
		jm_setData_1__hU(jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, 1)), jm_getData_0(jr_aget(jm_getBufferedImages_0(l_imageComparisonInfo), 1)))
		if (jexc != 0) {
			return 0
		}
	}
	var l_bufferedImageGraphicsArray int64 = 0
	_ = l_bufferedImageGraphicsArray
	l_bufferedImageGraphicsArray = jr_newArray(MotionRectanglesImageInputOutput__uget_NUMBER_OF_IMAGES(this))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73216 bool = true
		_ = jfirst_N73216
		for {
			if (!jfirst_N73216) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73216 = false
			if (!jt(jb((l_index < MotionRectanglesImageInputOutput__uget_NUMBER_OF_IMAGES(this))))) {
				break
			}
			jr_aset(l_bufferedImageGraphicsArray, l_index, jm_getGraphics_0(jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, l_index))))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_rectangelList int64 = jm_getVector_0(l_motionRectangles)
	_ = l_rectangelList
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_rectangelList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index2 int64 = 0
		_ = l_index2
		var jfirst_N73454 bool = true
		_ = jfirst_N73454
		for {
			if (!jfirst_N73454) {
				l_index2 = ji((l_index2 + 1))
			}
			jfirst_N73454 = false
			if (!jt(jb((l_index2 < l_size)))) {
				break
			}
			var l_motionRectangle int64 = jm_get_1__hI(l_rectangelList, l_index2)
			_ = l_motionRectangle
			if (jexc != 0) {
				break
			}
			var l_rectangle int64 = jm_getRectangle_0(l_motionRectangle)
			_ = l_rectangle
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N73571 bool = true
				_ = jfirst_N73571
				for {
					if (!jfirst_N73571) {
						l_index = ji((l_index + 1))
					}
					jfirst_N73571 = false
					if (!jt(jb((l_index < MotionRectanglesImageInputOutput__uget_NUMBER_OF_IMAGES(this))))) {
						break
					}
					jm_setColor_1__hU(jr_aget(l_bufferedImageGraphicsArray, l_index), Color__sget_ORANGE())
					if (jexc != 0) {
						break
					}
					jm_drawRect_4__hIIII(jr_aget(l_bufferedImageGraphicsArray, l_index), jgetf_x(l_rectangle), jgetf_y(l_rectangle), jgetf_width(l_rectangle), jgetf_height(l_rectangle))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_imagePersistanceUtil int64 = ImagePersistanceUtil__s_getInstance_0()
	_ = l_imagePersistanceUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jb((MotionRectanglesImageInputOutput__uget_NUMBER_OF_IMAGES(this) > 1))) {
		jm_saveWithImageIO_2__hSU(l_imagePersistanceUtil, jm_toString_0(l_filePathStringBuffer1), jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, 1)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_saveWithImageIO_2__hSU(l_imagePersistanceUtil, jm_toString_0(l_filePathStringBuffer2), jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, 0)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((MotionRectanglesImageInputOutput__uget_NUMBER_OF_IMAGES(this) > 2))) {
		jm_saveWithImageIO_2__hSU(l_imagePersistanceUtil, jm_toString_0(l_filePathStringBuffer3), jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, 2)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_009788772306 int64 = 0
var jls_25d24bba75a0 int64 = 0
var jls_9dfbb16a98d8 int64 = 0
var jls_2efb10d587d2 int64 = 0
var jls_560c6f5f00e1 int64 = 0
var jls_aa34cc27a39d int64 = 0

