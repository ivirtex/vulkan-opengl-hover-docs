[**vkGetPhysicalDeviceQueueFamilyDataGraphOpticalFlowImageFormatsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphOpticalFlowImageFormatsARM.html) — Query image formats for data graph optical flow

To enumerate the supported image formats for a specific data graph optical flow usage, call:

```c
// Provided by VK_ARM_data_graph_optical_flow
VkResult vkGetPhysicalDeviceQueueFamilyDataGraphOpticalFlowImageFormatsARM(
    VkPhysicalDevice physicalDevice,
    uint32_t queueFamilyIndex,
    const VkQueueFamilyDataGraphPropertiesARM* pQueueFamilyDataGraphProperties,
    const VkDataGraphOpticalFlowImageFormatInfoARM* pOpticalFlowImageFormatInfo,
    uint32_t* pFormatCount,
    VkDataGraphOpticalFlowImageFormatPropertiesARM* pImageFormatProperties);
```

## Parameters

- `physicalDevice` is the physical device being queried.
- `queueFamilyIndex` is the index of the queue family being queried.
- `pQueueFamilyDataGraphProperties` is a pointer to a [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html) structure that selects the processing engine and operation set for which the properties are queried.
- `pOpticalFlowImageFormatInfo` is a pointer to a [VkDataGraphOpticalFlowImageFormatInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatInfoARM.html) structure specifying the optical flow usage for which information is returned.
- `pFormatCount` is a pointer to an integer related to the number of optical flow properties available or queried, as described below.
- `pImageFormatProperties` is a pointer to an array of [VkDataGraphOpticalFlowImageFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatPropertiesARM.html) structures in which supported formats and image parameters are returned.

## Description

If `pImageFormatProperties` is `NULL`, then the number of optical flow properties supported for the given `physicalDevice` is returned in `pFormatCount`. Otherwise, `pFormatCount` **must** point to a variable set by the user to the number of elements in the `pImageFormatProperties` array, and on return the variable is overwritten with the number of values actually written to `pImageFormatProperties`. If the value of `pFormatCount` is less than the number of optical flow properties supported, at most `pFormatCount` values will be written to `pImageFormatProperties`, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available values were returned. Before creating an image to be used as an optical flow image, obtain the supported image creation parameters by querying with [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) and [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) using one of the reported formats and adding [VkDataGraphOpticalFlowImageFormatInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatInfoARM.html) to the `pNext` chain of [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html). When querying the parameters with [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) for images used for optical flow operations, the [VkDataGraphOpticalFlowImageFormatInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatInfoARM.html)::`usage` field should contain one or more of the bits defined in [VkDataGraphOpticalFlowImageUsageFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html).

### Valid Usage

- `pQueueFamilyDataGraphProperties` **must** point to a structure whose `operation` member has its `name` member equal to `OpticalFlow`

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_EXTENSION_NOT_PRESENT`, `VK_ERROR_FORMAT_NOT_SUPPORTED`, `VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

> [VK\_FORMAT\_B8G8R8A8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R8G8B8A8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R8G8B8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_B8G8R8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), and [VK\_FORMAT\_B10G11R11\_UFLOAT\_PACK32](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) are initially supported for images with [optical flow usage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#opticalflow-usageARM) [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_USAGE\_INPUT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html).
>
> [VK\_FORMAT\_R16G16\_SFLOAT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) is initially supported for images with [optical flow usage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#opticalflow-usageARM) [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_USAGE\_OUTPUT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html) and [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_USAGE\_HINT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html).
>
> [VK\_FORMAT\_R16\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) is initially supported for images with [optical flow usage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#opticalflow-usageARM) [VK\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_USAGE\_COST\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html).

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphOpticalFlowImageFormatInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatInfoARM.html), [VkDataGraphOpticalFlowImageFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatPropertiesARM.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)
