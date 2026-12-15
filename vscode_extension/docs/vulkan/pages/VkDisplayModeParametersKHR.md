[**VkDisplayModeParametersKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeParametersKHR.html) — Structure describing display parameters associated with a display mode

The `VkDisplayModeParametersKHR` structure is defined as:

```c
// Provided by VK_KHR_display
typedef struct VkDisplayModeParametersKHR {
    VkExtent2D visibleRegion;
    uint32_t refreshRate;
} VkDisplayModeParametersKHR;
```

## Members

- `visibleRegion` is the 2D extents of the visible region.
- `refreshRate` is a `uint32_t` that is the number of times the display is refreshed each second multiplied by 1000.

## Description

> For example, a 60Hz display mode would report a `refreshRate` of 60,000.

### Valid Usage

- The `width` member of `visibleRegion` **must** be greater than `0`
- The `height` member of `visibleRegion` **must** be greater than `0`
- `refreshRate` **must** be greater than `0`

## See Also

[VK\_KHR\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_display.html), [VkDisplayModeCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeCreateInfoKHR.html), [VkDisplayModePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModePropertiesKHR.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html)
