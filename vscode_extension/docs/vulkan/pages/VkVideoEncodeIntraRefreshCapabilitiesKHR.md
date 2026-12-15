[**VkVideoEncodeIntraRefreshCapabilitiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshCapabilitiesKHR.html) — Structure describing video encode intra refresh capabilities for a video profile

When calling [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) with `pVideoProfile->videoCodecOperation` specifying an encode operation, the [VkVideoEncodeIntraRefreshCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshCapabilitiesKHR.html) structure **can** be included in the `pNext` chain of the [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html) structure to retrieve capabilities specific to video encode intra refresh.

The `VkVideoEncodeIntraRefreshCapabilitiesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_intra_refresh
typedef struct VkVideoEncodeIntraRefreshCapabilitiesKHR {
    VkStructureType sType;
    void* pNext;
    VkVideoEncodeIntraRefreshModeFlagsKHR intraRefreshModes;
    uint32_t maxIntraRefreshCycleDuration;
    uint32_t maxIntraRefreshActiveReferencePictures;
    VkBool32 partitionIndependentIntraRefreshRegions;
    VkBool32 nonRectangularIntraRefreshRegions;
} VkVideoEncodeIntraRefreshCapabilitiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `intraRefreshModes` is a bitmask of [VkVideoEncodeIntraRefreshModeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshModeFlagBitsKHR.html) values indicating the set of supported [intra refresh modes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-modes).
- `maxIntraRefreshCycleDuration` specifies the maximum supported [intra refresh cycle duration](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-cycle-duration).
- `maxIntraRefreshActiveReferencePictures` is the maximum number of [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures) when encoding pictures with [intra refresh](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh) enabled. This capability indicates additional restrictions beyond the maximum number of [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures) supported by the video profile, as reported in [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html)::`maxActiveReferencePictures` and the maximum requested at video session creation time in [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html)::`maxActiveReferencePictures`.
- `partitionIndependentIntraRefreshRegions` specifies whether the implementation supports intra refresh regions that are independent of the picture partitioning used during encoding. If it is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then pictures **can** be encoded with multiple picture partitions, independent of the used intra refresh mode. Otherwise, pictures **cannot** be encoded with multiple picture partitions with any intra refresh mode other than [VK\_VIDEO\_ENCODE\_INTRA\_REFRESH\_MODE\_PER\_PICTURE\_PARTITION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshModeFlagBitsKHR.html).

  > This capability is only indicative for [AV1 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-profile) and does not impose any restrictions on the application as implementations may change the application requested picture partitioning according to implementation-specific restrictions.
- `nonRectangularIntraRefreshRegions` specifies whether the implementation supports non-rectangular intra refresh regions.

  > If this capability is not supported, then using per picture partition intra refresh may impose additional restrictions on the number of picture partitions a picture can be encoded with.

## See Also

[VK\_KHR\_video\_encode\_intra\_refresh](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_intra_refresh.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeIntraRefreshModeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshModeFlagsKHR.html)
