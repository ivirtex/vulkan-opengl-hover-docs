[**VkVideoEncodeSessionParametersGetInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersGetInfoKHR.html) — Structure specifying parameters for retrieving encoded video session parameter data

The `VkVideoEncodeSessionParametersGetInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_queue
typedef struct VkVideoEncodeSessionParametersGetInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkVideoSessionParametersKHR videoSessionParameters;
} VkVideoEncodeSessionParametersGetInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `videoSessionParameters` is the [VkVideoSessionParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersKHR.html) object to retrieve encoded parameter data from.

## Description

Depending on the used video encode operation, additional codec-specific structures **may** need to be included in the `pNext` chain of this structure to identify the specific video session parameters to retrieve encoded parameter data for, as described in the corresponding sections.

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoSessionParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersKHR.html), [vkGetEncodedVideoSessionParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetEncodedVideoSessionParametersKHR.html)
