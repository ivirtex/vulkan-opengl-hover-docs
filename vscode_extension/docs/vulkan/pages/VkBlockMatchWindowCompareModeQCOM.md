[**VkBlockMatchWindowCompareModeQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlockMatchWindowCompareModeQCOM.html) — Block match window compare modes

The [VkBlockMatchWindowCompareModeQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlockMatchWindowCompareModeQCOM.html) enum describes how block match values within the window are compared. [VkBlockMatchWindowCompareModeQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlockMatchWindowCompareModeQCOM.html) is defined as:

```c
// Provided by VK_QCOM_image_processing2
typedef enum VkBlockMatchWindowCompareModeQCOM {
    VK_BLOCK_MATCH_WINDOW_COMPARE_MODE_MIN_QCOM = 0,
    VK_BLOCK_MATCH_WINDOW_COMPARE_MODE_MAX_QCOM = 1,
} VkBlockMatchWindowCompareModeQCOM;
```

## Description

- [VK\_BLOCK\_MATCH\_WINDOW\_COMPARE\_MODE\_MIN\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlockMatchWindowCompareModeQCOM.html) specifies that windowed block match operations return the minimum error within the window.
- [VK\_BLOCK\_MATCH\_WINDOW\_COMPARE\_MODE\_MAX\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlockMatchWindowCompareModeQCOM.html) specifies that windowed block match operations return the maximum error within the window.

## See Also

[VK\_QCOM\_image\_processing2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_image_processing2.html), [VkSamplerBlockMatchWindowCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerBlockMatchWindowCreateInfoQCOM.html)
