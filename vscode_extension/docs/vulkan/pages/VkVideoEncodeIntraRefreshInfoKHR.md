[**VkVideoEncodeIntraRefreshInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshInfoKHR.html) — Structure specifying video encode intra refresh parameters

The `VkVideoEncodeIntraRefreshInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_intra_refresh
typedef struct VkVideoEncodeIntraRefreshInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t intraRefreshCycleDuration;
    uint32_t intraRefreshIndex;
} VkVideoEncodeIntraRefreshInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `intraRefreshCycleDuration` is the used [intra refresh cycle duration](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-cycle-duration).
- `intraRefreshIndex` is the [intra refresh index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-index) of the encoded picture.

## See Also

[VK\_KHR\_video\_encode\_intra\_refresh](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_intra_refresh.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
