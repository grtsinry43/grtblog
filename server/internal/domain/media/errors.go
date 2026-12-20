package media

import "errors"

var ErrUploadFileNotFound = errors.New("上传文件不存在")
var ErrInvalidUploadType = errors.New("无效的上传类型")
var ErrNotImage = errors.New("仅支持压缩图片文件")
var ErrUnsupportedImageFormat = errors.New("暂不支持压缩该图片格式")
var ErrInvalidTargetSize = errors.New("目标大小必须大于 0")
