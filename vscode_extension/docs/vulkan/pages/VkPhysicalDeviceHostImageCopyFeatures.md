[**VkPhysicalDeviceHostImageCopyFeatures**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHostImageCopyFeatures.html) — Structure indicating support for copies to or from images from host memory

The `VkPhysicalDeviceHostImageCopyFeatures` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPhysicalDeviceHostImageCopyFeatures {
    VkStructureType sType;
    void* pNext;
    VkBool32 hostImageCopy;
} VkPhysicalDeviceHostImageCopyFeatures;
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to VkPhysicalDeviceHostImageCopyFeatures
typedef VkPhysicalDeviceHostImageCopyFeatures VkPhysicalDeviceHostImageCopyFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `hostImageCopy` indicates that the implementation supports copying from host memory to images using the [vkCopyMemoryToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImage.html) command, copying from images to host memory using the [vkCopyImageToMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToMemory.html) command, and copying between images using the [vkCopyImageToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToImage.html) command.

If the `VkPhysicalDeviceHostImageCopyFeatures` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceHostImageCopyFeatures`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
