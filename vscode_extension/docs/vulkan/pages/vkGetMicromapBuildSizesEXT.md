[**vkGetMicromapBuildSizesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMicromapBuildSizesEXT.html) — Retrieve the required size for a micromap

To get the build sizes for a micromap, call:

```c
// Provided by VK_EXT_opacity_micromap
void vkGetMicromapBuildSizesEXT(
    VkDevice device,
    VkAccelerationStructureBuildTypeKHR buildType,
    const VkMicromapBuildInfoEXT* pBuildInfo,
    VkMicromapBuildSizesInfoEXT* pSizeInfo);
```

## Parameters

- `device` is the logical device that will be used for creating the micromap.
- `buildType` defines whether host or device operations (or both) are being queried for.
- `pBuildInfo` is a pointer to a [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html) structure describing parameters of a build operation.
- `pSizeInfo` is a pointer to a [VkMicromapBuildSizesInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildSizesInfoEXT.html) structure which returns the size required for a micromap and the sizes required for the scratch buffers, given the build parameters. The size requirements for a scratch buffer **may** be zero.

## Description

The `dstMicromap`, `mode`, `data`, `scratchData`, and `triangleArray` members of `pBuildInfo` are ignored by this command.

A micromap created with the `micromapSize` returned by this command supports any build with a [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html) structure subject to the following properties:

- The build command is a host build command, and `buildType` is [VK\_ACCELERATION\_STRUCTURE\_BUILD\_TYPE\_HOST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildTypeKHR.html) or [VK\_ACCELERATION\_STRUCTURE\_BUILD\_TYPE\_HOST\_OR\_DEVICE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildTypeKHR.html)
- The build command is a device build command, and `buildType` is [VK\_ACCELERATION\_STRUCTURE\_BUILD\_TYPE\_DEVICE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildTypeKHR.html) or [VK\_ACCELERATION\_STRUCTURE\_BUILD\_TYPE\_HOST\_OR\_DEVICE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildTypeKHR.html)
- For [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html):

  - Its `type` and `flags` members are equal to `pBuildInfo->type` and `pBuildInfo->flags`, respectively.
  - The sum of usage information in either `pUsageCounts` or `ppUsageCounts` is equal to the sum of usage information in either `pBuildInfo->pUsageCounts` or `pBuildInfo->ppUsageCounts`.

Similarly, the `buildScratchSize` value will support any build command specifying the [VK\_BUILD\_MICROMAP\_MODE\_BUILD\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapModeEXT.html) `mode` under the above conditions.

### Valid Usage

- The [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapEXT) feature **must** be enabled
- If `device` was created with multiple physical devices, the [`bufferDeviceAddressMultiDevice`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressMultiDevice) feature **must** be enabled

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkAccelerationStructureBuildTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildTypeKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html), [VkMicromapBuildSizesInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildSizesInfoEXT.html)
