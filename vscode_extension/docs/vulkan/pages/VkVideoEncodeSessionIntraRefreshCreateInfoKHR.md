[**VkVideoEncodeSessionIntraRefreshCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionIntraRefreshCreateInfoKHR.html) — Video encode session intra refresh parameters

The `VkVideoEncodeSessionIntraRefreshCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_intra_refresh
typedef struct VkVideoEncodeSessionIntraRefreshCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkVideoEncodeIntraRefreshModeFlagBitsKHR intraRefreshMode;
} VkVideoEncodeSessionIntraRefreshCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `intraRefreshMode` is a [VkVideoEncodeIntraRefreshModeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshModeFlagBitsKHR.html) specifying the used [intra refresh mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-modes).

## See Also

[VK\_KHR\_video\_encode\_intra\_refresh](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_intra_refresh.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeIntraRefreshModeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshModeFlagBitsKHR.html)
