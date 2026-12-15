[**vkGetPhysicalDeviceUbmPresentationSupportSEC**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceUbmPresentationSupportSEC.html) — Query physical device for presentation to UBM

To determine whether a queue family of a physical device supports presentation to a UBM compositor, call:

```c
// Provided by VK_SEC_ubm_surface
VkBool32 vkGetPhysicalDeviceUbmPresentationSupportSEC(
    VkPhysicalDevice physicalDevice,
    uint32_t queueFamilyIndex,
    struct ubm_device* device);
```

## Parameters

- `physicalDevice` is the physical device.
- `queueFamilyIndex` is the queue family index.
- `device` is a pointer to the `ubm_device` associated with a UBM compositor.

## Description

This platform-specific function **can** be called prior to creating a surface.

### Valid Usage

- `device` **must** point to a valid UBM `ubm_device`
- `queueFamilyIndex` **must** be less than `pQueueFamilyPropertyCount` returned by `vkGetPhysicalDeviceQueueFamilyProperties` for the given `physicalDevice`

## See Also

[VK\_SEC\_ubm\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SEC_ubm_surface.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
