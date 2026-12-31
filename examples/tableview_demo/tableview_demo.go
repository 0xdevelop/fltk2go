package tableview_demo

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/tableview"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

type Server struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	IP     string `json:"ip"`
	Status string `json:"status"`
}

type ServerList struct {
	Servers []Server `json:"servers"`
}

type ServerTableDataSource struct {
	servers []Server
}

type ServerTableDelegate struct{}

func (ds *ServerTableDataSource) NumberOfRows(tv *tableview.TableView) int {
	return len(ds.servers)
}

func (ds *ServerTableDataSource) CellForColumn(tv *tableview.TableView, row, col int) *tableview.TableViewCell {
	if row < 0 || row >= len(ds.servers) {
		return nil
	}

	cell := tv.Dequeue("server_cell")
	if cell == nil {
		cell = tableview.NewCell("server_cell")
	}
	server := ds.servers[row]
	cell.SetText([]string{server.ID, server.Name, server.IP, server.Status}[col])

	return cell
}

func (delegate *ServerTableDelegate) DidSelectRow(tv *tableview.TableView, row int) {
	fmt.Printf("选中了第 %d 行\n", row)
}

func (delegate *ServerTableDelegate) RowHeight(tv *tableview.TableView, row int) int {
	return 0 // 使用默认行高
}

func BuildView(parent *view.UIView) view.Viewable {
	servers, err := loadServers()
	if err != nil {
		fmt.Printf("加载服务器数据失败: %v\n", err)
		return nil
	}

	title := label.NewUILabelWithOptions(&foundation.Rect{X: 24, Y: 24, Width: 600, Height: 36}, "服务器列表", label.StyleFor(label.Title))
	parent.AddSubview(title)

	refreshBtn := button.NewUIButton(&foundation.Rect{X: 684, Y: 24, Width: 100, Height: 36}, "刷新数据").SetVariant(button.Primary)
	parent.AddSubview(refreshBtn)

	tv, err := tableview.New(24, 76, 760, 480)
	if err != nil {
		fmt.Printf("创建表格失败: %v\n", err)
		return nil
	}

	for _, column := range []tableview.TableColumn{
		{Identifier: "id", Title: "编号", Width: 100},
		{Identifier: "name", Title: "名称", Width: 240},
		{Identifier: "ip", Title: "IP 地址", Width: 240},
		{Identifier: "status", Title: "状态", Width: 160},
	} {
		tv.AddColumn(column)
	}

	parent.AddSubview(tv)

	dataSource := &ServerTableDataSource{servers: servers.Servers}
	delegate := &ServerTableDelegate{}
	tv.SetDataSource(dataSource)
	tv.SetDelegate(delegate)

	fmt.Println("表格视图演示程序启动成功")
	fmt.Printf("加载服务器数据完成，共 %d 台服务器\n", len(servers.Servers))

	refreshBtn.OnTouchUpInside(func() {
		fmt.Println("刷新服务器数据")
		newServers, err := loadServers()
		if err == nil {
			dataSource.servers = newServers.Servers
			tv.ReloadData()
			fmt.Printf("刷新完成，共 %d 台服务器\n", len(newServers.Servers))
		} else {
			fmt.Printf("刷新失败: %v\n", err)
		}
	})

	return nil
}

// loadServers 从 JSON 文件加载服务器数据，可在 examples 根目录或示例目录下运行。
func loadServers() (*ServerList, error) {
	var data []byte
	var err error
	for _, filename := range []string{"tableview_demo/servers.json", "servers.json"} {
		data, err = os.ReadFile(filename)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	var serverList ServerList
	err = json.Unmarshal(data, &serverList)
	if err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return &serverList, nil
}
