[**VkVideoReferenceIntraRefreshInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceIntraRefreshInfoKHR.html) — Structure specifying video reference picture intra refresh parameters

The `VkVideoReferenceIntraRefreshInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_intra_refresh
typedef struct VkVideoReferenceIntraRefreshInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t dirtyIntraRefreshRegions;
} VkVideoReferenceIntraRefreshInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `dirtyIntraRefreshRegions` is the number of [dirty intra refresh regions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-dirty-intra-refresh-regions) in the reference picture.

## See Also

[VK\_KHR\_video\_encode\_intra\_refresh](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_intra_refresh.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
