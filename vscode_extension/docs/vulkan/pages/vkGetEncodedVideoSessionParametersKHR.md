[**vkGetEncodedVideoSessionParametersKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetEncodedVideoSessionParametersKHR.html) — Get encoded parameter sets from a video session parameters object

Encoded parameter data **can** be retrieved from a video session parameters object created with a video encode operation using the command:

```c
// Provided by VK_KHR_video_encode_queue
VkResult vkGetEncodedVideoSessionParametersKHR(
    VkDevice device,
    const VkVideoEncodeSessionParametersGetInfoKHR* pVideoSessionParametersInfo,
    VkVideoEncodeSessionParametersFeedbackInfoKHR* pFeedbackInfo,
    size_t* pDataSize,
    void* pData);
```

## Parameters

- `device` is the logical device that owns the video session parameters object.
- `pVideoSessionParametersInfo` is a pointer to a [VkVideoEncodeSessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersGetInfoKHR.html) structure specifying the parameters of the encoded parameter data to retrieve.
- `pFeedbackInfo` is either `NULL` or a pointer to a [VkVideoEncodeSessionParametersFeedbackInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersFeedbackInfoKHR.html) structure in which feedback about the requested parameter data is returned.
- `pDataSize` is a pointer to a `size_t` value related to the amount of encode parameter data returned, as described below.
- `pData` is either `NULL` or a pointer to a buffer to write the encoded parameter data to.

## Description

If `pData` is `NULL`, then the size of the encoded parameter data, in bytes, that **can** be retrieved is returned in `pDataSize`. Otherwise, `pDataSize` **must** point to a variable set by the application to the size of the buffer, in bytes, pointed to by `pData`, and on return the variable is overwritten with the number of bytes actually written to `pData`. If `pDataSize` is less than the size of the encoded parameter data that **can** be retrieved, then no data will be written to `pData`, zero will be written to `pDataSize`, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that no encoded parameter data was returned.

If `pFeedbackInfo` is not `NULL` then the members of the [VkVideoEncodeSessionParametersFeedbackInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersFeedbackInfoKHR.html) structure and any additional structures included in its `pNext` chain that are applicable to the video session parameters object specified in `pVideoSessionParametersInfo->videoSessionParameters` will be filled with feedback about the requested parameter data on all successful calls to this command.

> This includes the cases when `pData` is `NULL` or when [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned by the command, and enables the application to determine whether the implementation [overrode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides) any of the requested video session parameters without actually needing to retrieve the encoded parameter data itself.

> This query does not behave consistently with the behavior described in [Opaque Binary Data Results](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-binaryresults), for historical reasons.
>
> If the amount of data available is larger than the passed `pDataSize`, the query returns a [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) success status instead of a [VK\_ERROR\_NOT\_ENOUGH\_SPACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error status, and writes zero to `pDataSize`.

### Valid Usage

- `pVideoSessionParametersInfo->videoSessionParameters` **must** have been created with an encode operation
- If `pVideoSessionParametersInfo->videoSessionParameters` was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H264\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), then the `pNext` chain of `pVideoSessionParametersInfo` **must** include a [VkVideoEncodeH264SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html) structure
- If `pVideoSessionParametersInfo->videoSessionParameters` was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H264\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), then for the [VkVideoEncodeH264SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html) structure included in the `pNext` chain of `pVideoSessionParametersInfo`, if its `writeStdSPS` member is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then `pVideoSessionParametersInfo->videoSessionParameters` **must** contain a `StdVideoH264SequenceParameterSet` entry with `seq_parameter_set_id` matching [VkVideoEncodeH264SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html)::`stdSPSId`
- If `pVideoSessionParametersInfo->videoSessionParameters` was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H264\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), then for the [VkVideoEncodeH264SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html) structure included in the `pNext` chain of `pVideoSessionParametersInfo`, if its `writeStdPPS` member is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then `pVideoSessionParametersInfo->videoSessionParameters` **must** contain a `StdVideoH264PictureParameterSet` entry with `seq_parameter_set_id` and `pic_parameter_set_id` matching [VkVideoEncodeH264SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html)::`stdSPSId` and [VkVideoEncodeH264SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html)::`stdPPSId`, respectively
- If `pVideoSessionParametersInfo->videoSessionParameters` was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H265\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), then the `pNext` chain of `pVideoSessionParametersInfo` **must** include a [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html) structure
- If `pVideoSessionParametersInfo->videoSessionParameters` was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H265\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), then for the [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html) structure included in the `pNext` chain of `pVideoSessionParametersInfo`, if its `writeStdVPS` member is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then `pVideoSessionParametersInfo->videoSessionParameters` **must** contain a `StdVideoH265VideoParameterSet` entry with `vps_video_parameter_set_id` matching [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`stdVPSId`
- If `pVideoSessionParametersInfo->videoSessionParameters` was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H265\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), then for the [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html) structure included in the `pNext` chain of `pVideoSessionParametersInfo`, if its `writeStdSPS` member is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then `pVideoSessionParametersInfo->videoSessionParameters` **must** contain a `StdVideoH265SequenceParameterSet` entry with `sps_video_parameter_set_id` and `sps_seq_parameter_set_id` matching [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`stdVPSId` and [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`stdSPSId`, respectively
- If `pVideoSessionParametersInfo->videoSessionParameters` was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H265\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), then for the [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html) structure included in the `pNext` chain of `pVideoSessionParametersInfo`, if its `writeStdPPS` member is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then `pVideoSessionParametersInfo->videoSessionParameters` **must** contain a `StdVideoH265PictureParameterSet` entry with `sps_video_parameter_set_id`, `pps_seq_parameter_set_id`, and `pps_pic_parameter_set_id` matching [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`stdVPSId`, [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`stdSPSId`, and [VkVideoEncodeH265SessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html)::`stdPPSId`, respectively

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkVideoEncodeSessionParametersFeedbackInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersFeedbackInfoKHR.html), [VkVideoEncodeSessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersGetInfoKHR.html)
