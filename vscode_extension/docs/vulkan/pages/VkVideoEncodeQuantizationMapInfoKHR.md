[**VkVideoEncodeQuantizationMapInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQuantizationMapInfoKHR.html) — Structure specifying quantization map information to use for video encode operations

The `VkVideoEncodeQuantizationMapInfoKHR` structure **can** be included in the `pNext` chain of the [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html) structure passed to the [vkCmdEncodeVideoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEncodeVideoKHR.html) command to specify the quantization map used by the issued video encode operations.

The `VkVideoEncodeQuantizationMapInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_quantization_map
typedef struct VkVideoEncodeQuantizationMapInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkImageView quantizationMap;
    VkExtent2D quantizationMapExtent;
} VkVideoEncodeQuantizationMapInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `quantizationMap` specifies the image view to use as the quantization map.
- `quantizationMapExtent` specifies the extent of the image subregion of `quantizationMap` to use as the quantization map starting at offset (0,0).

### Valid Usage

- `quantizationMapExtent.width` **must** be less than or equal to the width of `quantizationMap`
- `quantizationMapExtent.height` **must** be less than or equal to the height of `quantizationMap`

## See Also

[VK\_KHR\_video\_encode\_quantization\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_quantization_map.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
