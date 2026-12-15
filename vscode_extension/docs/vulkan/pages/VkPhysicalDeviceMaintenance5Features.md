[**VkPhysicalDeviceMaintenance5Features**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance5Features.html) — Structure describing whether the implementation supports maintenance5 functionality

The `VkPhysicalDeviceMaintenance5Features` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPhysicalDeviceMaintenance5Features {
    VkStructureType sType;
    void* pNext;
    VkBool32 maintenance5;
} VkPhysicalDeviceMaintenance5Features;
```

```c
// Provided by VK_KHR_maintenance5
// Equivalent to VkPhysicalDeviceMaintenance5Features
typedef VkPhysicalDeviceMaintenance5Features VkPhysicalDeviceMaintenance5FeaturesKHR;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `maintenance5` indicates that the implementation supports the following:

  - The ability to expose support for the optional format [VK\_FORMAT\_A1B5G5R5\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html).
  - The ability to expose support for the optional format [VK\_FORMAT\_A8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html).
  - A property to indicate that multisample coverage operations are performed after sample counting in EarlyFragmentTests mode.
  - Creating a `VkBufferView` with a subset of the associated `VkBuffer` usage using [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html).
  - A new function [vkCmdBindIndexBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer2.html), allowing a range of memory to be bound as an index buffer.
  - [vkGetDeviceProcAddr](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceProcAddr.html) will return `NULL` for function pointers of core functions for versions higher than the version requested by the application.
  - [vkCmdBindVertexBuffers2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers2.html) supports using [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html) in the `pSizes` parameter.
  - If `PointSize` is not written, a default value of `1.0` is used for the size of points.
  - [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) **can** be added as a chained structure to pipeline creation via [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), rather than having to create a shader module.
  - A function [vkGetRenderingAreaGranularity](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRenderingAreaGranularity.html) to query the optimal render area for a dynamic rendering instance.
  - A property to indicate that depth/stencil texturing operations with [VK\_COMPONENT\_SWIZZLE\_ONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) have defined behavior.
  - [vkGetDeviceImageSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageSubresourceLayout.html) allows an application to perform a [vkGetImageSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout.html) query without having to create an image.
  - [VK\_REMAINING\_ARRAY\_LAYERS](https://docs.vulkan.org/refpages/latest/refpages/source/VK_REMAINING_ARRAY_LAYERS.html) as the `layerCount` member of [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html).
  - A property to indicate whether `PointSize` controls the final rasterization of polygons if [polygon mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-polygonmode) is [VK\_POLYGON\_MODE\_POINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html).
  - Two properties to indicate the non-strict line rasterization algorithm used.
  - Two new flags words [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html) and [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html).
  - Physical-device-level functions **can** now be called with any value in the valid range for a type beyond the defined enumerants, such that applications can avoid checking individual features, extensions, or versions before querying supported properties of a particular enumerant.
  - Copies between images of any type are allowed, with 1D images treated as 2D images with a height of `1`.

If the `VkPhysicalDeviceMaintenance5Features` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceMaintenance5Features`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
