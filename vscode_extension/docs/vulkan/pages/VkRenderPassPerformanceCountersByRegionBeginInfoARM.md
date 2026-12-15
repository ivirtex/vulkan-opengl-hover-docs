[**VkRenderPassPerformanceCountersByRegionBeginInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassPerformanceCountersByRegionBeginInfoARM.html) — Structure specifying per region performance counters

The `VkRenderPassPerformanceCountersByRegionBeginInfoARM` structure is defined as:

```c
// Provided by VK_ARM_performance_counters_by_region
typedef struct VkRenderPassPerformanceCountersByRegionBeginInfoARM {
    VkStructureType sType;
    void* pNext;
    uint32_t counterAddressCount;
    const VkDeviceAddress* pCounterAddresses;
    VkBool32 serializeRegions;
    uint32_t counterIndexCount;
    uint32_t* pCounterIndices;
} VkRenderPassPerformanceCountersByRegionBeginInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `counterAddressCount` is the number of entries in the `pCounterAddresses` array.
- `pCounterAddresses` is a pointer to an array of [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) where performance counter data will be written.
- `serializeRegions` controls whether the implementation serializes the execution of each region.
- `counterIndexCount` is the number of entries in the `pCounterIndices` array.
- `pCounterIndices` is a pointer to an array of [VkPerformanceCounterARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterARM.html)::`counterID` values, as enumerated by [vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM.html), to enable in this render pass instance.

## Description

Performance counters values are written to each element of `pCounterAddresses` in an implementation-dependent manner. These writes execute in the [VK\_PIPELINE\_STAGE\_2\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.

The index into this array is calculated as:

```c
uint32_t index = s * L + l;
```

where `s` is the physical subpass index, `L` is the maximum number of views or layers in the current render pass instance, and `l` is the index of the current view or layer.

When using a render pass object with multiple subpasses, an implementation **may** merge one or more subpasses. The physical subpass index represents the index into the set of subpasses that remain after such merge operations are done.

> The `VK_EXT_subpass_merge_feedback` extension can be used to determine which if any subpasses have been merged. The physical subpass index is equal to the `postMergeIndex` value provided in [VkRenderPassSubpassFeedbackInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSubpassFeedbackInfoEXT.html).

Within each element of `pCounterAddresses`, counter values are written in framebuffer-space order if [VkPhysicalDevicePerformanceCountersByRegionPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerformanceCountersByRegionPropertiesARM.html)::`identityTransformOrder` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

Each counter value is written as an unsigned 32-bit integer value.

If the render pass has a fragment density map, performance counter values are only written for regions where the fragment area is unchanged.

### Valid Usage

- `counterAddressCount` **must** be equal to S × L, where S is the number of subpasses in the current render pass instance, and L is the number of layers in the current render pass instance or the index of the most significant bit of any view mask in the current render pass instance + `1`
- For each element of `pCounterAddresses` that is not `0`, if the buffer from which it was queried is non-sparse then it **must** be bound completely and contiguously to a single [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object
- For each element of `pCounterAddresses`\[i], all device addresses between `pCounterAddresses`\[i] and `pCounterAddresses`\[i] plus N - 1, **must** be in the buffer device address range of the same buffer, where N is given by `N = \mathbin{align}\left(\left\lceil w/rsw \right\rceil \times \mathbin{align}\left(c \times sizeof(uint32\_t), ra\right), rsa\right) \times \left\lceil h/rsh \right\rceil`, where `w` is the value of [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)::`renderArea.extent.width`, `h` is the value of [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)::`renderArea.extent.height`, `rsw` is the value of [VkPhysicalDevicePerformanceCountersByRegionPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerformanceCountersByRegionPropertiesARM.html)::`performanceCounterRegionSize.width`, `rsh` is the value of [VkPhysicalDevicePerformanceCountersByRegionPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerformanceCountersByRegionPropertiesARM.html)::`performanceCounterRegionSize.height`, `c` is the value of `counterIndexCount`, `ra` is the value of [VkPhysicalDevicePerformanceCountersByRegionPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerformanceCountersByRegionPropertiesARM.html)::`regionAlignment`, and `rsa` is the value of [VkPhysicalDevicePerformanceCountersByRegionPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerformanceCountersByRegionPropertiesARM.html)::`rowStrideAlignment`
- `counterIndexCount` **must** be less than or equal to [VkPhysicalDevicePerformanceCountersByRegionPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerformanceCountersByRegionPropertiesARM.html)::`maxPerRegionPerformanceCounters`

## See Also

[VK\_ARM\_performance\_counters\_by\_region](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_performance_counters_by_region.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
