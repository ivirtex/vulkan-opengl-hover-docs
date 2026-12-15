[**VkPhysicalDeviceVulkan14Features**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan14Features.html) — Structure describing the Vulkan 1.4 features that can be supported by an implementation

The `VkPhysicalDeviceVulkan14Features` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPhysicalDeviceVulkan14Features {
    VkStructureType sType;
    void* pNext;
    VkBool32 globalPriorityQuery;
    VkBool32 shaderSubgroupRotate;
    VkBool32 shaderSubgroupRotateClustered;
    VkBool32 shaderFloatControls2;
    VkBool32 shaderExpectAssume;
    VkBool32 rectangularLines;
    VkBool32 bresenhamLines;
    VkBool32 smoothLines;
    VkBool32 stippledRectangularLines;
    VkBool32 stippledBresenhamLines;
    VkBool32 stippledSmoothLines;
    VkBool32 vertexAttributeInstanceRateDivisor;
    VkBool32 vertexAttributeInstanceRateZeroDivisor;
    VkBool32 indexTypeUint8;
    VkBool32 dynamicRenderingLocalRead;
    VkBool32 maintenance5;
    VkBool32 maintenance6;
    VkBool32 pipelineProtectedAccess;
    VkBool32 pipelineRobustness;
    VkBool32 hostImageCopy;
    VkBool32 pushDescriptor;
} VkPhysicalDeviceVulkan14Features;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `globalPriorityQuery` indicates whether the implementation supports the ability to query global queue priorities.
- `shaderSubgroupRotate` specifies whether shader modules **can** declare the `GroupNonUniformRotateKHR` capability.
- `shaderSubgroupRotateClustered` specifies whether shader modules **can** use the `ClusterSize` operand to `OpGroupNonUniformRotateKHR`.
- `shaderFloatControls2` specifies whether shader modules **can** declare the `FloatControls2` capability.
- `shaderExpectAssume` specifies whether shader modules **can** declare the `ExpectAssumeKHR` capability.
- `rectangularLines` indicates whether the implementation supports [rectangular line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines).
- `bresenhamLines` indicates whether the implementation supports [Bresenham-style line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-bresenham).
- `smoothLines` indicates whether the implementation supports [smooth line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-smooth).
- `stippledRectangularLines` indicates whether the implementation supports [stippled line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-stipple) with [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) lines.
- `stippledBresenhamLines` indicates whether the implementation supports [stippled line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-stipple) with [VK\_LINE\_RASTERIZATION\_MODE\_BRESENHAM](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) lines.
- `stippledSmoothLines` indicates whether the implementation supports [stippled line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-stipple) with [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_SMOOTH](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) lines.
- `vertexAttributeInstanceRateDivisor` specifies whether vertex attribute fetching may be repeated in the case of instanced rendering.
- `vertexAttributeInstanceRateZeroDivisor` specifies whether a zero value for [VkVertexInputBindingDivisorDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDivisorDescription.html)::`divisor` is supported.
- `indexTypeUint8` indicates that [VK\_INDEX\_TYPE\_UINT8](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) can be used with [vkCmdBindIndexBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer2.html) and [vkCmdBindIndexBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer.html).
- `dynamicRenderingLocalRead` specifies that the implementation supports local reads inside dynamic render pass instances using the [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html) command.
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
- `maintenance6` indicates that the implementation supports the following:

  - [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) **can** be used when binding an index buffer.
  - [VkBindMemoryStatus](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindMemoryStatus.html) **can** be included in the `pNext` chain of the [VkBindBufferMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfo.html) and [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html) structures, enabling applications to retrieve [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) values for individual memory binding operations.
  - [VkPhysicalDeviceMaintenance6Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Properties.html)::`blockTexelViewCompatibleMultipleLayers` property to indicate that the implementation supports creating image views with [VK\_IMAGE\_CREATE\_BLOCK\_TEXEL\_VIEW\_COMPATIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) where the `layerCount` member of `subresourceRange` is greater than `1`.
  - [VkPhysicalDeviceMaintenance6Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Properties.html)::`maxCombinedImageSamplerDescriptorCount` property which indicates the maximum number of descriptors required for sampled images with [Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion).
  - A [VkPhysicalDeviceMaintenance6Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Properties.html)::`fragmentShadingRateClampCombinerInputs` property which indicates whether the implementation clamps the inputs to fragment shading rate combiner operations.
- `pipelineProtectedAccess` indicates whether the implementation supports specifying protected access on individual pipelines.
- `pipelineRobustness` indicates that robustness **can** be requested on a per-pipeline-stage granularity.
- `hostImageCopy` indicates that the implementation supports copying from host memory to images using the [vkCopyMemoryToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImage.html) command, copying from images to host memory using the [vkCopyImageToMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToMemory.html) command, and copying between images using the [vkCopyImageToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToImage.html) command.
- `pushDescriptor` indicates that the implementation supports push descriptors.

If the `VkPhysicalDeviceVulkan14Features` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceVulkan14Features`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
