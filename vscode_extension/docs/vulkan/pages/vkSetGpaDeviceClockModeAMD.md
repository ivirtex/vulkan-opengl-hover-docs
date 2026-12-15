[**vkSetGpaDeviceClockModeAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetGpaDeviceClockModeAMD.html) — Setting a device clock

To set or query GPU clocks, call:

```c
// Provided by VK_AMD_gpa_interface
VkResult vkSetGpaDeviceClockModeAMD(
    VkDevice device,
    VkGpaDeviceClockModeInfoAMD* pInfo);
```

## Parameters

- `device` is the logical device that sets the clocks.
- `pInfo` is a pointer to a [VkGpaDeviceClockModeInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeInfoAMD.html) structure specifying the clock mode to set or query.

### Valid Usage

- The [`VkPhysicalDeviceGpaFeaturesAMD`::`clockModes`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-clockModes) feature **must** be enabled

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkGpaDeviceClockModeInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeInfoAMD.html)
