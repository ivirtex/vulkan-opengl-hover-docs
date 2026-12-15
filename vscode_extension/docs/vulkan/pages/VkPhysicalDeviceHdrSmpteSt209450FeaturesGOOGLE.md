[**VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE.html) — Structure describing whether SMPTE ST 2094-50 metadata is supported

The `VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE` structure is defined as:

```c
// Provided by VK_GOOGLE_hdr_smpte_st_209450_metadata
typedef struct VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE {
    VkStructureType sType;
    void* pNext;
    VkBool32 hdrSmpteSt209450;
} VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `hdrSmpteSt209450` specifies whether SMPTE ST 2094-50 metadata is supported.

## Description

If the `VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_GOOGLE\_hdr\_smpte\_st\_209450\_metadata](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GOOGLE_hdr_smpte_st_209450_metadata.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
