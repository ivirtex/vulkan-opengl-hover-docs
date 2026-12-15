[**vkGetPhysicalDeviceOpticalFlowImageFormatsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceOpticalFlowImageFormatsNV.html) — Query image formats for optical flow

To enumerate the supported image formats for a specific optical flow usage, call:

```c
// Provided by VK_NV_optical_flow
VkResult vkGetPhysicalDeviceOpticalFlowImageFormatsNV(
    VkPhysicalDevice physicalDevice,
    const VkOpticalFlowImageFormatInfoNV* pOpticalFlowImageFormatInfo,
    uint32_t* pFormatCount,
    VkOpticalFlowImageFormatPropertiesNV* pImageFormatProperties);
```

## Parameters

- `physicalDevice` is the physical device being queried.
- `pOpticalFlowImageFormatInfo` is a pointer to a [VkOpticalFlowImageFormatInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowImageFormatInfoNV.html) structure specifying the optical flow usage for which information is returned.
- `pFormatCount` is a pointer to an integer related to the number of optical flow properties available or queried, as described below.
- `pImageFormatProperties` is a pointer to an array of [VkOpticalFlowImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowImageFormatPropertiesNV.html) structures in which supported formats and image parameters are returned.

## Description

If `pImageFormatProperties` is `NULL`, then the number of optical flow properties supported for the given `physicalDevice` is returned in `pFormatCount`. Otherwise, `pFormatCount` **must** point to a variable set by the application to the number of elements in the `pImageFormatProperties` array, and on return the variable is overwritten with the number of values actually written to `pImageFormatProperties`. If the value of `pFormatCount` is less than the number of optical flow properties supported, at most `pFormatCount` values will be written to `pImageFormatProperties`, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available values were returned.

Before creating an image to be used as an optical flow frame, obtain the supported image creation parameters by querying with [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) and [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) using one of the reported formats and adding [VkOpticalFlowImageFormatInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowImageFormatInfoNV.html) to the `pNext` chain of [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html).

When querying the parameters with [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) for images used for optical flow operations, the [VkOpticalFlowImageFormatInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowImageFormatInfoNV.html)::`usage` field **must** contain one or more of the bits defined in [VkOpticalFlowUsageFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowUsageFlagBitsNV.html).

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_EXTENSION_NOT_PRESENT`, `VK_ERROR_FORMAT_NOT_SUPPORTED`, `VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

> [VK\_FORMAT\_B8G8R8A8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) and [VK\_FORMAT\_G8\_B8R8\_2PLANE\_420\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) are initially supported for images with [optical flow usage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#opticalflow-usage) [VK\_OPTICAL\_FLOW\_USAGE\_INPUT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowUsageFlagBitsNV.html).
>
> [VK\_FORMAT\_R16G16\_SFIXED5\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) is initially supported for images with [optical flow usage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#opticalflow-usage) [VK\_OPTICAL\_FLOW\_USAGE\_OUTPUT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowUsageFlagBitsNV.html), [VK\_OPTICAL\_FLOW\_USAGE\_HINT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowUsageFlagBitsNV.html) and [VK\_OPTICAL\_FLOW\_USAGE\_GLOBAL\_FLOW\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowUsageFlagBitsNV.html).
>
> [VK\_FORMAT\_R8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) and [VK\_FORMAT\_R32\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) are initially supported for images with [optical flow usage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#opticalflow-usage) [VK\_OPTICAL\_FLOW\_USAGE\_COST\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowUsageFlagBitsNV.html). It is recommended to use [VK\_FORMAT\_R8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) because of the lower bandwidth.

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkOpticalFlowImageFormatInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowImageFormatInfoNV.html), [VkOpticalFlowImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowImageFormatPropertiesNV.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
